package store

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"moneypot/internal/budget"
)

func TestLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	mtime := time.Date(2026, 12, 12, 18, 4, 11, 0, time.UTC)
	write := func(name, content string, modTime time.Time) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %q: %v", name, err)
		}
		if err := os.Chtimes(path, modTime, modTime); err != nil {
			t.Fatalf("chtimes %q: %v", name, err)
		}
	}
	write("Groceries.txt", groceriesFile, mtime)
	write("Broken.txt", brokenFile, mtime)

	t.Run("clean", func(t *testing.T) {
		loaded, err := s.Load("Groceries")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}

		if loaded.Name != "Groceries" {
			t.Errorf("Name = %q, want %q", loaded.Name, "Groceries")
		}
		if loaded.Max != 125000 {
			t.Errorf("Max = %d, want 125000", loaded.Max)
		}
		if loaded.Currency != budget.USD {
			t.Errorf("Currency = %q, want %q", loaded.Currency, budget.USD)
		}

		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"},
			{Index: 1, Date: "2026-12-10", Amount: -21000, Note: "Bakery cake"},
		}
		if !slices.Equal(loaded.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", loaded.Entries, wantEntries)
		}
		if len(loaded.Warnings) != 0 {
			t.Errorf("Warnings = %+v, want none", loaded.Warnings)
		}
		if loaded.ReadOnly() {
			t.Error("clean budget reported as read-only")
		}
		if loaded.UpdatedAt.Unix() != mtime.Unix() {
			t.Errorf("UpdatedAt = %v, want %v", loaded.UpdatedAt, mtime)
		}
		if want := testEtag([]byte(groceriesFile)); loaded.Etag != want {
			t.Errorf("Etag = %q, want %q", loaded.Etag, want)
		}
	})

	t.Run("case-insensitive", func(t *testing.T) {
		loaded, err := s.Load("gRoCeRiEs.TxT")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if loaded.Name != "Groceries" {
			t.Errorf("Name = %q, want canonical %q", loaded.Name, "Groceries")
		}
		if loaded.Etag != testEtag([]byte(groceriesFile)) {
			t.Errorf("Etag = %q, want content hash", loaded.Etag)
		}
	})

	t.Run("warning", func(t *testing.T) {
		loaded, err := s.Load("broken")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !loaded.ReadOnly() {
			t.Error("malformed budget was not marked read-only")
		}
		if len(loaded.Warnings) != 2 {
			t.Errorf("warning count = %d, want 2", len(loaded.Warnings))
		}
		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-11", Amount: -100, Note: "Ok"},
		}
		if !slices.Equal(loaded.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", loaded.Entries, wantEntries)
		}
		if loaded.Name != "Broken" {
			t.Errorf("Name = %q, want %q", loaded.Name, "Broken")
		}
	})

	t.Run("missing", func(t *testing.T) {
		if _, err := s.Load("Nope"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Load error = %v, want ErrNotFound", err)
		}
	})

	t.Run("oversized", func(t *testing.T) {
		path := filepath.Join(dir, "Huge.txt")
		if err := os.WriteFile(path, []byte(strings.Repeat("x", maxFileSize+1)), 0o644); err != nil {
			t.Fatalf("write oversized file: %v", err)
		}
		if _, err := s.Load("Huge"); !errors.Is(err, ErrTooLarge) {
			t.Errorf("Load error = %v, want ErrTooLarge", err)
		}
	})
}
