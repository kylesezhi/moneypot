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

func TestUpdateBudget(t *testing.T) {
	t.Parallel()

	t.Run("max only", func(t *testing.T) {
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

		updated, err := s.Update("Groceries", added.Etag, nil, ptr(int64(200000)))
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Name != "Groceries" {
			t.Errorf("Name = %q, want %q", updated.Name, "Groceries")
		}
		if updated.Max != 200000 {
			t.Errorf("Max = %d, want 200000", updated.Max)
		}
		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen"},
		}
		if !slices.Equal(updated.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, wantEntries)
		}
		if updated.Etag == added.Etag {
			t.Error("etag did not change after max update")
		}

		wantContent := "max: 2000.00\ncurrency: USD\n\n2026-12-09  -145.00  Linen\n"
		assertFileContent(t, filepath.Join(dir, "Groceries.txt"), wantContent)
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
		}
	})

	t.Run("rename only", func(t *testing.T) {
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
		before, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read before: %v", err)
		}

		updated, err := s.Update("Groceries", "", ptr("Food"), nil)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Name != "Food" {
			t.Errorf("Name = %q, want %q", updated.Name, "Food")
		}
		if updated.Max != added.Max {
			t.Errorf("Max = %d, want %d", updated.Max, added.Max)
		}
		if updated.Etag != added.Etag {
			t.Errorf("rename changed the etag: %q -> %q", added.Etag, updated.Etag)
		}
		assertFileContent(t, filepath.Join(dir, "Food.txt"), string(before))

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if names := summaryNames(list); !slices.Equal(names, []string{"Food"}) {
			t.Errorf("names = %v, want [Food]", names)
		}
	})

	t.Run("combined max and rename", func(t *testing.T) {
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

		updated, err := s.Update("Groceries", added.Etag, ptr("Food.txt"), ptr(int64(300000)))
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Name != "Food" {
			t.Errorf("Name = %q, want %q", updated.Name, "Food")
		}
		if updated.Max != 300000 {
			t.Errorf("Max = %d, want 300000", updated.Max)
		}
		wantEntries := []budget.Entry{
			{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen"},
		}
		if !slices.Equal(updated.Entries, wantEntries) {
			t.Errorf("Entries = %+v, want %+v", updated.Entries, wantEntries)
		}

		wantContent := "max: 3000.00\ncurrency: USD\n\n2026-12-09  -145.00  Linen\n"
		assertFileContent(t, filepath.Join(dir, "Food.txt"), wantContent)
		if want := testEtag([]byte(wantContent)); updated.Etag != want {
			t.Errorf("Etag = %q, want %q", updated.Etag, want)
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if names := summaryNames(list); !slices.Equal(names, []string{"Food"}) {
			t.Errorf("names = %v, want [Food]", names)
		}
	})

	t.Run("case-only rename", func(t *testing.T) {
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
		before, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read before: %v", err)
		}

		updated, err := s.Update("Groceries", "", ptr("GROCERIES"), nil)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if updated.Name != "GROCERIES" {
			t.Errorf("Name = %q, want %q", updated.Name, "GROCERIES")
		}
		if updated.Etag != created.Etag {
			t.Errorf("rename changed the etag: %q -> %q", created.Etag, updated.Etag)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read dir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "GROCERIES.txt" {
			t.Errorf("dir entries = %v, want [GROCERIES.txt]", entries)
		}
		assertFileContent(t, filepath.Join(dir, "GROCERIES.txt"), string(before))
	})

	t.Run("collision", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		groceries, err := s.Create("Groceries", 125000, budget.USD)
		if err != nil {
			t.Fatalf("Create Groceries: %v", err)
		}
		if _, err := s.Create("Food", 100000, budget.CLP); err != nil {
			t.Fatalf("Create Food: %v", err)
		}
		beforeGroceries, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read Groceries: %v", err)
		}
		beforeFood, err := os.ReadFile(filepath.Join(dir, "Food.txt"))
		if err != nil {
			t.Fatalf("read Food: %v", err)
		}

		if _, err := s.Update("Groceries", groceries.Etag, ptr("food"), nil); !errors.Is(err, ErrAlreadyExists) {
			t.Errorf("rename collision error = %v, want ErrAlreadyExists", err)
		}
		if _, err := s.Update("Groceries", groceries.Etag, ptr("FOOD"), ptr(int64(999))); !errors.Is(err, ErrAlreadyExists) {
			t.Errorf("combined collision error = %v, want ErrAlreadyExists", err)
		}
		if err := os.Mkdir(filepath.Join(dir, "Blocked.txt"), 0o755); err != nil {
			t.Fatalf("mkdir Blocked.txt: %v", err)
		}
		if _, err := s.Update("Groceries", groceries.Etag, ptr("Blocked"), nil); !errors.Is(err, ErrAlreadyExists) {
			t.Errorf("directory collision error = %v, want ErrAlreadyExists", err)
		}

		afterGroceries, err := os.ReadFile(filepath.Join(dir, "Groceries.txt"))
		if err != nil {
			t.Fatalf("read Groceries after failures: %v", err)
		}
		if !bytes.Equal(beforeGroceries, afterGroceries) {
			t.Error("failed updates changed Groceries")
		}
		afterFood, err := os.ReadFile(filepath.Join(dir, "Food.txt"))
		if err != nil {
			t.Fatalf("read Food after failures: %v", err)
		}
		if !bytes.Equal(beforeFood, afterFood) {
			t.Error("failed updates changed Food")
		}
	})

	t.Run("missing source", func(t *testing.T) {
		t.Parallel()

		s, err := New(t.TempDir())
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := s.Update("Nope", "", nil, ptr(int64(100))); !errors.Is(err, ErrNotFound) {
			t.Errorf("max update error = %v, want ErrNotFound", err)
		}
		if _, err := s.Update("Nope", "", ptr("New"), nil); !errors.Is(err, ErrNotFound) {
			t.Errorf("rename error = %v, want ErrNotFound", err)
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

		renamed, err := s.Update("Broken", "", ptr("Kept"), nil)
		if err != nil {
			t.Fatalf("rename read-only budget: %v", err)
		}
		if renamed.Name != "Kept" {
			t.Errorf("Name = %q, want %q", renamed.Name, "Kept")
		}
		if !renamed.ReadOnly() {
			t.Error("renamed budget is no longer read-only")
		}
		assertFileContent(t, filepath.Join(dir, "Kept.txt"), broken)

		if _, err := s.Update("Kept", renamed.Etag, nil, ptr(int64(20000))); !errors.Is(err, ErrReadOnly) {
			t.Errorf("max update error = %v, want ErrReadOnly", err)
		}
		assertFileContent(t, filepath.Join(dir, "Kept.txt"), broken)
	})

	t.Run("stale max update", func(t *testing.T) {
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

		if _, err := s.Update("Groceries", added.Etag, nil, ptr(int64(200000))); !errors.Is(err, ErrStale) {
			t.Errorf("max update error = %v, want ErrStale", err)
		}
		if _, err := s.Update("Groceries", added.Etag, ptr("Food"), ptr(int64(200000))); !errors.Is(err, ErrStale) {
			t.Errorf("combined update error = %v, want ErrStale", err)
		}
		assertFileContent(t, path, external)

		// Rename-only does not rewrite content and ignores the etag.
		renamed, err := s.Update("Groceries", added.Etag, ptr("Food"), nil)
		if err != nil {
			t.Fatalf("rename-only: %v", err)
		}
		if renamed.Name != "Food" {
			t.Errorf("Name = %q, want %q", renamed.Name, "Food")
		}
		assertFileContent(t, filepath.Join(dir, "Food.txt"), external)
	})

	t.Run("invalid updates do not mutate", func(t *testing.T) {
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
		path := filepath.Join(dir, "Groceries.txt")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read original: %v", err)
		}

		for _, max := range []int64{0, -1} {
			if _, err := s.Update("Groceries", created.Etag, nil, &max); !errors.Is(err, ErrInvalid) {
				t.Errorf("max %d error = %v, want ErrInvalid", max, err)
			}
		}
		for _, newName := range []string{"", " . ", ".hidden", "a/b", strings.Repeat("a", 101)} {
			if _, err := s.Update("Groceries", created.Etag, &newName, nil); !errors.Is(err, ErrInvalid) {
				t.Errorf("newName %q error = %v, want ErrInvalid", newName, err)
			}
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read file after failures: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Error("invalid updates changed the file")
		}
	})
}

func summaryNames(summaries []budget.Summary) []string {
	names := make([]string, len(summaries))
	for i, summary := range summaries {
		names[i] = summary.Name
	}
	return names
}
