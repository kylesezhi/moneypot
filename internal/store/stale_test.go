package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"moneypot/internal/budget"
)

func TestStale(t *testing.T) {
	t.Parallel()

	external := "max: 1250.00\ncurrency: USD\n\n2026-12-11  -1.00  Hand edit\n"

	mutations := []struct {
		name  string
		run   func(s *Store, etag string) (budget.Budget, error)
		check func(t *testing.T, updated budget.Budget)
	}{
		{
			name: "add",
			run: func(s *Store, etag string) (budget.Budget, error) {
				return s.AddEntry("Groceries", etag, "2026-12-12", -200, "New")
			},
			check: func(t *testing.T, updated budget.Budget) {
				if len(updated.Entries) != 2 {
					t.Errorf("entry count = %d, want 2", len(updated.Entries))
				}
				if last := updated.Entries[len(updated.Entries)-1]; last.Note != "New" {
					t.Errorf("last entry = %+v, want note New", last)
				}
			},
		},
		{
			name: "edit",
			run: func(s *Store, etag string) (budget.Budget, error) {
				return s.UpdateEntry("Groceries", etag, 0, EntryPatch{Note: ptr("Edited")})
			},
			check: func(t *testing.T, updated budget.Budget) {
				if len(updated.Entries) != 1 || updated.Entries[0].Note != "Edited" {
					t.Errorf("Entries = %+v, want one with note Edited", updated.Entries)
				}
			},
		},
		{
			name: "delete",
			run: func(s *Store, etag string) (budget.Budget, error) {
				return s.DeleteEntry("Groceries", etag, 0)
			},
			check: func(t *testing.T, updated budget.Budget) {
				if len(updated.Entries) != 0 {
					t.Errorf("Entries = %+v, want none", updated.Entries)
				}
			},
		},
		{
			name: "max",
			run: func(s *Store, etag string) (budget.Budget, error) {
				return s.Update("Groceries", etag, nil, ptr(int64(200000)))
			},
			check: func(t *testing.T, updated budget.Budget) {
				if updated.Max != 200000 {
					t.Errorf("Max = %d, want 200000", updated.Max)
				}
				if len(updated.Entries) != 1 || updated.Entries[0].Note != "Hand edit" {
					t.Errorf("Entries = %+v, want the external hand edit", updated.Entries)
				}
			},
		},
	}

	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			s, err := New(dir)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			created, err := s.Create("Groceries", 125000, budget.USD)
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			added, err := s.AddEntry("Groceries", created.Etag, "2026-12-09", -14500, "Linen")
			if err != nil {
				t.Fatalf("AddEntry: %v", err)
			}

			// Simulate a hand edit after the client loaded the budget.
			path := filepath.Join(dir, "Groceries.txt")
			if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
				t.Fatalf("external write: %v", err)
			}

			if _, err := mutation.run(s, added.Etag); !errors.Is(err, ErrStale) {
				t.Errorf("mutation with stale etag error = %v, want ErrStale", err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read after stale: %v", err)
			}
			if !bytes.Equal(after, []byte(external)) {
				t.Errorf("stale mutation changed the file:\n got = %q\nwant = %q", after, external)
			}

			// Reloading the current etag lets the same mutation succeed.
			current, err := s.Load("Groceries")
			if err != nil {
				t.Fatalf("reload: %v", err)
			}
			updated, err := mutation.run(s, current.Etag)
			if err != nil {
				t.Fatalf("mutation with reloaded etag: %v", err)
			}
			mutation.check(t, updated)
		})
	}
}
