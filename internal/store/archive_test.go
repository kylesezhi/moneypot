package store

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"moneypot/internal/budget"
)

func TestArchive(t *testing.T) {
	t.Parallel()

	t.Run("normal", func(t *testing.T) {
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
		if _, err := s.AddEntry("Groceries", created.Etag, "2026-12-09", -14500, "Linen"); err != nil {
			t.Fatalf("AddEntry: %v", err)
		}
		before, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read before: %v", err)
		}

		if err := s.Archive("groceries"); err != nil {
			t.Fatalf("Archive: %v", err)
		}

		if _, err := os.Stat(filepath.Join(dir, "Groceries.txt")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("main budget still exists (stat error = %v)", err)
		}
		assertFileContent(t, filepath.Join(dir, "archive", "Groceries.txt"), string(before))

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("archived budget still listed: %+v", list)
		}
	})

	t.Run("repeated archives and re-create", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		contents := []string{
			"max: 1000.00\ncurrency: USD\n\n2026-12-09  -1.00  First\n",
			"max: 2000.00\ncurrency: USD\n\n2026-12-10  -2.00  Second\n",
			"max: 3000.00\ncurrency: USD\n\n2026-12-11  -3.00  Third\n",
		}
		for _, content := range contents {
			path := filepath.Join(dir, "Groceries.txt")
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			if err := s.Archive("Groceries"); err != nil {
				t.Fatalf("Archive: %v", err)
			}
		}

		assertFileContent(t, filepath.Join(dir, "archive", "Groceries.txt"), contents[0])
		assertFileContent(t, filepath.Join(dir, "archive", "Groceries-2.txt"), contents[1])
		assertFileContent(t, filepath.Join(dir, "archive", "Groceries-3.txt"), contents[2])

		// The name is free again once archived.
		recreated, err := s.Create("Groceries", 500000, budget.CLP)
		if err != nil {
			t.Fatalf("re-create after archive: %v", err)
		}
		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if names := summaryNames(list); !slices.Equal(names, []string{"Groceries"}) {
			t.Errorf("names = %v, want [Groceries]", names)
		}
		if list[0].Max != recreated.Max {
			t.Errorf("listed max = %d, want %d", list[0].Max, recreated.Max)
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

		if err := s.Archive("broken"); err != nil {
			t.Fatalf("Archive read-only budget: %v", err)
		}
		assertFileContent(t, filepath.Join(dir, "archive", "Broken.txt"), broken)

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("archived read-only budget still listed: %+v", list)
		}
	})

	t.Run("missing", func(t *testing.T) {
		t.Parallel()

		s, err := New(t.TempDir())
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if err := s.Archive("Nope"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Archive error = %v, want ErrNotFound", err)
		}
	})
}
