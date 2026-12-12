package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"moneypot/internal/budget"
)

func TestEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("missing budgets", func(t *testing.T) {
		t.Parallel()

		s, err := New(t.TempDir())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		if _, err := s.Load("Nope"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Load error = %v, want ErrNotFound", err)
		}
		if _, err := s.AddEntry("Nope", "sha256:missing", "2026-12-09", -1, ""); !errors.Is(err, ErrNotFound) {
			t.Errorf("AddEntry error = %v, want ErrNotFound", err)
		}
		if _, err := s.UpdateEntry("Nope", "sha256:missing", 0, EntryPatch{Note: ptr("x")}); !errors.Is(err, ErrNotFound) {
			t.Errorf("UpdateEntry error = %v, want ErrNotFound", err)
		}
		if _, err := s.DeleteEntry("Nope", "sha256:missing", 0); !errors.Is(err, ErrNotFound) {
			t.Errorf("DeleteEntry error = %v, want ErrNotFound", err)
		}
		if _, err := s.Update("Nope", "sha256:missing", nil, ptr(int64(100))); !errors.Is(err, ErrNotFound) {
			t.Errorf("max Update error = %v, want ErrNotFound", err)
		}
		if _, err := s.Update("Nope", "", ptr("New"), nil); !errors.Is(err, ErrNotFound) {
			t.Errorf("rename error = %v, want ErrNotFound", err)
		}
		if err := s.Archive("Nope"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Archive error = %v, want ErrNotFound", err)
		}
	})

	t.Run("permission errors", func(t *testing.T) {
		t.Parallel()

		if os.Geteuid() == 0 {
			t.Skip("root can read files regardless of mode")
		}

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := s.Create("Groceries", 100000, budget.USD); err != nil {
			t.Fatalf("Create: %v", err)
		}
		path := filepath.Join(dir, "Groceries.txt")
		if err := os.Chmod(path, 0o000); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

		if _, err := s.Load("Groceries"); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("Load error = %v, want a permission error", err)
		}
		if _, err := s.List(); err == nil {
			t.Error("List succeeded with an unreadable budget")
		}
	})

	t.Run("file size limit boundary", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		prefix := "max: 10.00\ncurrency: USD\n\n"
		padding := maxFileSize - len(prefix) - 2 // "#" plus the trailing newline
		content := prefix + "#" + strings.Repeat("x", padding) + "\n"
		if len(content) != maxFileSize {
			t.Fatalf("fixture size = %d, want %d", len(content), maxFileSize)
		}
		if err := os.WriteFile(filepath.Join(dir, "AtLimit.txt"), []byte(content), 0o644); err != nil {
			t.Fatalf("write at-limit file: %v", err)
		}

		loaded, err := s.Load("AtLimit")
		if err != nil {
			t.Fatalf("Load at limit: %v", err)
		}
		if loaded.Max != 1000 {
			t.Errorf("Max = %d, want 1000", loaded.Max)
		}
		if loaded.ReadOnly() {
			t.Errorf("at-limit file is read-only: %+v", loaded.Warnings)
		}

		if err := os.WriteFile(filepath.Join(dir, "Over.txt"), []byte(content+"x"), 0o644); err != nil {
			t.Fatalf("write oversized file: %v", err)
		}
		if _, err := s.Load("Over"); !errors.Is(err, ErrTooLarge) {
			t.Errorf("Load over limit error = %v, want ErrTooLarge", err)
		}
	})

	t.Run("non-UTF8 bytes", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		content := append([]byte("max: 10.00\ncurrency: USD\n\n2026-12-09  -1.00  "), 0xff, '\n')
		path := filepath.Join(dir, "Bad.txt")
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatalf("write invalid UTF-8: %v", err)
		}

		loaded, err := s.Load("Bad")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !loaded.ReadOnly() {
			t.Fatal("invalid UTF-8 budget is not read-only")
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 1 || !list[0].ReadOnly {
			t.Errorf("List = %+v, want one read-only summary", list)
		}

		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read before: %v", err)
		}
		if _, err := s.AddEntry("Bad", loaded.Etag, "2026-12-10", -1, "New"); !errors.Is(err, ErrReadOnly) {
			t.Errorf("AddEntry error = %v, want ErrReadOnly", err)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read after: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Error("read-only write changed the invalid UTF-8 file")
		}
	})

	t.Run("empty file", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		path := filepath.Join(dir, "Empty.txt")
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatalf("write empty file: %v", err)
		}

		loaded, err := s.Load("Empty")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !loaded.ReadOnly() {
			t.Fatal("empty budget is not read-only")
		}
		if stored := loaded.Totals(); stored.Spent != 0 || stored.Remaining != 0 {
			t.Errorf("Totals = %+v, want zeroes", stored)
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 1 || !list[0].ReadOnly {
			t.Errorf("List = %+v, want one read-only summary", list)
		}
	})

	t.Run("ignored directory entries", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := s.Create("Groceries", 100000, budget.USD); err != nil {
			t.Fatalf("Create: %v", err)
		}

		if err := os.Mkdir(filepath.Join(dir, "Dir.txt"), 0o755); err != nil {
			t.Fatalf("mkdir Dir.txt: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
			t.Fatalf("mkdir nested: %v", err)
		}
		if err := os.Mkdir(filepath.Join(dir, "archive"), 0o755); err != nil {
			t.Fatalf("mkdir archive: %v", err)
		}
		for path, content := range map[string]string{
			"nested/Nested.txt":    "max: 10.00\ncurrency: USD\n",
			"archive/Archived.txt": "max: 10.00\ncurrency: USD\n",
			".hidden.txt":          "max: 10.00\ncurrency: USD\n",
			"notes.md":             "not a budget",
		} {
			if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o644); err != nil {
				t.Fatalf("write %q: %v", path, err)
			}
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if names := summaryNames(list); !slices.Equal(names, []string{"Groceries"}) {
			t.Errorf("names = %v, want [Groceries]", names)
		}

		for _, name := range []string{"Dir", "Nested", "Archived", "hidden", "notes"} {
			if _, err := s.Load(name); !errors.Is(err, ErrNotFound) {
				t.Errorf("Load(%q) error = %v, want ErrNotFound", name, err)
			}
		}
	})

	t.Run("mtime ordering ties", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for _, name := range []string{"Gamma", "Alpha", "Beta"} {
			if _, err := s.Create(name, 100000, budget.USD); err != nil {
				t.Fatalf("Create %q: %v", name, err)
			}
		}

		mtime := time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC)
		for _, name := range []string{"Gamma", "Alpha", "Beta"} {
			path := filepath.Join(dir, name+txtExt)
			if err := os.Chtimes(path, mtime, mtime); err != nil {
				t.Fatalf("chtimes %q: %v", name, err)
			}
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if names := summaryNames(list); !slices.Equal(names, []string{"Alpha", "Beta", "Gamma"}) {
			t.Errorf("tied names = %v, want lexical [Alpha Beta Gamma]", names)
		}
	})
}
