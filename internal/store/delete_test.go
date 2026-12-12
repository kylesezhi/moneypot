package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"moneypot/internal/budget"
)

func TestDeleteEntry(t *testing.T) {
	t.Parallel()

	t.Run("middle first and last", func(t *testing.T) {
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
		entries := []struct {
			date   string
			amount int64
			note   string
		}{
			{date: "2026-12-09", amount: -100, note: "First"},
			{date: "2026-12-10", amount: -200, note: "Middle"},
			{date: "2026-12-11", amount: -300, note: "Last"},
		}
		for _, entry := range entries {
			updated, err := s.AddEntry("Groceries", etag, entry.date, entry.amount, entry.note)
			if err != nil {
				t.Fatalf("AddEntry(%q): %v", entry.note, err)
			}
			etag = updated.Etag
		}

		updated, err := s.DeleteEntry("Groceries", etag, 1)
		if err != nil {
			t.Fatalf("delete middle: %v", err)
		}
		want := []budget.Entry{
			{Index: 0, Date: "2026-12-09", Amount: -100, Note: "First"},
			{Index: 1, Date: "2026-12-11", Amount: -300, Note: "Last"},
		}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("after middle delete Entries = %+v, want %+v", updated.Entries, want)
		}
		if updated.ReadOnly() {
			t.Error("updated budget is read-only")
		}
		wantContent := "max: 1250.00\ncurrency: USD\n\n" +
			"2026-12-09  -1.00  First\n" +
			"2026-12-11  -3.00  Last\n"
		assertFileContent(t, filepath.Join(dir, "Groceries.txt"), wantContent)
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
		}
		if updated.Etag == etag {
			t.Error("etag did not change after deleting an entry")
		}
		etag = updated.Etag

		updated, err = s.DeleteEntry("Groceries", etag, 0)
		if err != nil {
			t.Fatalf("delete first: %v", err)
		}
		want = []budget.Entry{
			{Index: 0, Date: "2026-12-11", Amount: -300, Note: "Last"},
		}
		if !slices.Equal(updated.Entries, want) {
			t.Errorf("after first delete Entries = %+v, want %+v", updated.Entries, want)
		}
		etag = updated.Etag

		updated, err = s.DeleteEntry("Groceries", etag, 0)
		if err != nil {
			t.Fatalf("delete last: %v", err)
		}
		if len(updated.Entries) != 0 {
			t.Errorf("after last delete Entries = %+v, want none", updated.Entries)
		}
		wantContent = "max: 1250.00\ncurrency: USD\n\n"
		assertFileContent(t, filepath.Join(dir, "Groceries.txt"), wantContent)
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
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
			if _, err := s.DeleteEntry("Groceries", added.Etag, index); !errors.Is(err, ErrNotFound) {
				t.Errorf("DeleteEntry index %d error = %v, want ErrNotFound", index, err)
			}
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after bounds failures: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Errorf("out-of-range delete changed the file:\nbefore = %q\nafter  = %q", before, after)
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

		if _, err := s.DeleteEntry("Groceries", added.Etag, 0); !errors.Is(err, ErrStale) {
			t.Errorf("DeleteEntry error = %v, want ErrStale", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after stale: %v", err)
		}
		if string(after) != external {
			t.Errorf("stale delete changed the file:\n got = %q\nwant = %q", after, external)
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

		if _, err := s.DeleteEntry("Broken", loaded.Etag, 0); !errors.Is(err, ErrReadOnly) {
			t.Errorf("DeleteEntry error = %v, want ErrReadOnly", err)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after rejection: %v", err)
		}
		if string(after) != broken {
			t.Errorf("read-only delete changed the file:\n got = %q\nwant = %q", after, broken)
		}
	})
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	if string(data) != want {
		t.Errorf("file content = %q, want %q", data, want)
	}
}
