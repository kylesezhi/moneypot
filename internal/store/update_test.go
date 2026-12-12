package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"moneypot/internal/budget"
)

func ptr[T any](v T) *T {
	return &v
}

func TestUpdateEntry(t *testing.T) {
	t.Parallel()

	t.Run("partial patches", func(t *testing.T) {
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
		etag := created.Etag

		updated, err := s.AddEntry("Groceries", etag, "2026-12-09", -14500, "Linen")
		if err != nil {
			t.Fatalf("AddEntry: %v", err)
		}
		previousEtag := updated.Etag

		updated, err = s.UpdateEntry("Groceries", previousEtag, 0, EntryPatch{Note: ptr("  Linen rentals  ")})
		if err != nil {
			t.Fatalf("note patch: %v", err)
		}
		want := []budget.Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"}}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("after note patch Entries = %+v, want %+v", updated.Entries, want)
		}
		if updated.Etag == previousEtag {
			t.Error("etag did not change after note patch")
		}
		previousEtag = updated.Etag

		updated, err = s.UpdateEntry("Groceries", previousEtag, 0, EntryPatch{Amount: ptr(int64(-15000))})
		if err != nil {
			t.Fatalf("amount patch: %v", err)
		}
		want = []budget.Entry{{Index: 0, Date: "2026-12-09", Amount: -15000, Note: "Linen rentals"}}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("after amount patch Entries = %+v, want %+v", updated.Entries, want)
		}
		if updated.Etag == previousEtag {
			t.Error("etag did not change after amount patch")
		}
		previousEtag = updated.Etag

		updated, err = s.UpdateEntry("Groceries", previousEtag, 0, EntryPatch{Date: ptr("2026-12-10")})
		if err != nil {
			t.Fatalf("date patch: %v", err)
		}
		want = []budget.Entry{{Index: 0, Date: "2026-12-10", Amount: -15000, Note: "Linen rentals"}}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("after date patch Entries = %+v, want %+v", updated.Entries, want)
		}
		if updated.Etag == previousEtag {
			t.Error("etag did not change after date patch")
		}

		wantContent := "max: 1250.00\ncurrency: USD\n\n2026-12-10  -150.00  Linen rentals\n"
		data, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
		}
	})

	t.Run("full patch", func(t *testing.T) {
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

		updated, err := s.UpdateEntry("Groceries", added.Etag, 0, EntryPatch{
			Date:   ptr("2026-12-11"),
			Amount: ptr(int64(1234)),
			Note:   ptr("Refund"),
		})
		if err != nil {
			t.Fatalf("UpdateEntry: %v", err)
		}
		want := []budget.Entry{{Index: 0, Date: "2026-12-11", Amount: 1234, Note: "Refund"}}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, want)
		}

		wantContent := "max: 1250.00\ncurrency: USD\n\n2026-12-11  12.34  Refund\n"
		data, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}
	})

	t.Run("sign preservation", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Credits", 100000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		added, err := s.AddEntry("Credits", created.Etag, "2026-12-09", 5000, "Deposit")
		if err != nil {
			t.Fatalf("AddEntry: %v", err)
		}

		updated, err := s.UpdateEntry("Credits", added.Etag, 0, EntryPatch{Note: ptr("Refund"), Date: ptr("2026-12-10")})
		if err != nil {
			t.Fatalf("UpdateEntry: %v", err)
		}
		want := []budget.Entry{{Index: 0, Date: "2026-12-10", Amount: 5000, Note: "Refund"}}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, want)
		}

		data, err := os.ReadFile(filepath.Join(dir, "Credits.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if !strings.Contains(string(data), "2026-12-10  50.00  Refund\n") {
			t.Errorf("file lost the positive amount: %q", data)
		}
	})

	t.Run("date change reorders", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		created, err := s.Create("Sorted", 100000, budget.USD)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		updated, err := s.AddEntry("Sorted", created.Etag, "2026-12-10", -200, "Second")
		if err != nil {
			t.Fatalf("AddEntry Second: %v", err)
		}
		updated, err = s.AddEntry("Sorted", updated.Etag, "2026-12-09", -100, "First")
		if err != nil {
			t.Fatalf("AddEntry First: %v", err)
		}

		// Index 0 is "First" in file order; moving its date after "Second"
		// must reorder the file and reindex the entries.
		updated, err = s.UpdateEntry("Sorted", updated.Etag, 0, EntryPatch{Date: ptr("2026-12-11")})
		if err != nil {
			t.Fatalf("UpdateEntry: %v", err)
		}
		want := []budget.Entry{
			{Index: 0, Date: "2026-12-10", Amount: -200, Note: "Second"},
			{Index: 1, Date: "2026-12-11", Amount: -100, Note: "First"},
		}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, want)
		}

		wantContent := "max: 1000.00\ncurrency: USD\n\n" +
			"2026-12-10  -2.00  Second\n" +
			"2026-12-11  -1.00  First\n"
		data, err := os.ReadFile(filepath.Join(dir, "Sorted.txt"))
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if string(data) != wantContent {
			t.Errorf("file content = %q, want %q", data, wantContent)
		}
	})

	t.Run("invalid patches do not mutate", func(t *testing.T) {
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
		path := filepath.Join(dir, "Groceries.txt")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read original: %v", err)
		}

		cases := []struct {
			name  string
			patch EntryPatch
		}{
			{name: "bad date", patch: EntryPatch{Date: ptr("2026-02-30")}},
			{name: "zero amount", patch: EntryPatch{Amount: ptr(int64(0))}},
			{name: "long note", patch: EntryPatch{Note: ptr(strings.Repeat("a", 501))}},
			{name: "control character", patch: EntryPatch{Note: ptr("line\nbreak")}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := s.UpdateEntry("Groceries", added.Etag, 0, tc.patch); !errors.Is(err, ErrInvalid) {
					t.Errorf("UpdateEntry error = %v, want ErrInvalid", err)
				}
				after, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read file after failure: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Errorf("failed patch changed the file:\nbefore = %q\nafter  = %q", before, after)
				}
			})
		}
	})

	t.Run("index bounds", func(t *testing.T) {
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
		path := filepath.Join(dir, "Groceries.txt")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read original: %v", err)
		}

		for _, index := range []int{-1, 1, 99} {
			if _, err := s.UpdateEntry("Groceries", added.Etag, index, EntryPatch{Note: ptr("Nope")}); !errors.Is(err, ErrNotFound) {
				t.Errorf("UpdateEntry index %d error = %v, want ErrNotFound", index, err)
			}
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after bounds failures: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Errorf("out-of-range patch changed the file:\nbefore = %q\nafter  = %q", before, after)
		}
	})

	t.Run("stale etag", func(t *testing.T) {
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

		external := "max: 1250.00\ncurrency: USD\n\n2026-12-11  -1.00  Hand edit\n"
		path := filepath.Join(dir, "Groceries.txt")
		if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
			t.Fatalf("external write: %v", err)
		}

		if _, err := s.UpdateEntry("Groceries", added.Etag, 0, EntryPatch{Note: ptr("Nope")}); !errors.Is(err, ErrStale) {
			t.Errorf("UpdateEntry error = %v, want ErrStale", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after stale: %v", err)
		}
		if string(after) != external {
			t.Errorf("stale patch changed the file:\n got = %q\nwant = %q", after, external)
		}
	})

	t.Run("read-only budget", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		broken := "max: 100.00\ncurrency: USD\n\n2026-12-11  -1.00  Ok\nnot a valid line\n"
		path := filepath.Join(dir, "Broken.txt")
		if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
			t.Fatalf("write broken budget: %v", err)
		}
		loaded, err := s.Load("Broken")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}

		if _, err := s.UpdateEntry("Broken", loaded.Etag, 0, EntryPatch{Note: ptr("Nope")}); !errors.Is(err, ErrReadOnly) {
			t.Errorf("UpdateEntry error = %v, want ErrReadOnly", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after rejection: %v", err)
		}
		if string(after) != broken {
			t.Errorf("read-only patch changed the file:\n got = %q\nwant = %q", after, broken)
		}
	})
}
