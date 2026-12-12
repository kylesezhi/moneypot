package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadOnly(t *testing.T) {
	t.Parallel()

	t.Run("content writes reject without changing bytes", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		path := filepath.Join(dir, "Broken.txt")
		if err := os.WriteFile(path, []byte(brokenFile), 0o644); err != nil {
			t.Fatalf("write broken budget: %v", err)
		}
		loaded, err := s.Load("Broken")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !loaded.ReadOnly() {
			t.Fatal("fixture is not read-only")
		}
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read before: %v", err)
		}

		mutations := []struct {
			name string
			run  func(etag string) error
		}{
			{
				name: "add",
				run: func(etag string) error {
					_, err := s.AddEntry("Broken", etag, "2026-12-12", -200, "New")
					return err
				},
			},
			{
				name: "edit",
				run: func(etag string) error {
					_, err := s.UpdateEntry("Broken", etag, 0, EntryPatch{Note: ptr("Edited")})
					return err
				},
			},
			{
				name: "delete",
				run: func(etag string) error {
					_, err := s.DeleteEntry("Broken", etag, 0)
					return err
				},
			},
			{
				name: "max",
				run: func(etag string) error {
					_, err := s.Update("Broken", etag, nil, ptr(int64(20000)))
					return err
				},
			},
		}
		for _, mutation := range mutations {
			t.Run(mutation.name, func(t *testing.T) {
				if err := mutation.run(loaded.Etag); !errors.Is(err, ErrReadOnly) {
					t.Errorf("mutation error = %v, want ErrReadOnly", err)
				}
				after, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read after rejection: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Errorf("rejected mutation changed the file:\nbefore = %q\nafter  = %q", before, after)
				}
			})
		}
	})

	t.Run("rename and archive still work", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		s, err := New(dir)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		path := filepath.Join(dir, "Broken.txt")
		if err := os.WriteFile(path, []byte(brokenFile), 0o644); err != nil {
			t.Fatalf("write broken budget: %v", err)
		}

		renamed, err := s.Update("Broken", "", ptr("Kept"), nil)
		if err != nil {
			t.Fatalf("rename read-only budget: %v", err)
		}
		if !renamed.ReadOnly() {
			t.Error("renamed budget is no longer read-only")
		}
		assertFileContent(t, filepath.Join(dir, "Kept.txt"), brokenFile)

		if err := s.Archive("Kept"); err != nil {
			t.Fatalf("archive read-only budget: %v", err)
		}
		assertFileContent(t, filepath.Join(dir, "archive", "Kept.txt"), brokenFile)

		list, err := s.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("archived read-only budget still listed: %+v", list)
		}
	})

	t.Run("header errors block writes", func(t *testing.T) {
		t.Parallel()

		fixtures := []struct {
			name    string
			content string
		}{
			{name: "unknown header", content: "max: 10.00\ncurrency: USD\nfoo: bar\n"},
			{name: "bad date", content: "max: 10.00\ncurrency: USD\n\n2026-02-30  -1.00  Bad\n"},
			{name: "bad amount", content: "max: 10.00\ncurrency: USD\n\n2026-12-09  -1.234  Too precise\n"},
			{name: "missing max", content: "currency: USD\n\n"},
			{name: "missing currency", content: "max: 10.00\n\n"},
			{name: "invalid currency", content: "max: 10.00\ncurrency: EUR\n\n"},
		}
		for _, fixture := range fixtures {
			t.Run(fixture.name, func(t *testing.T) {
				dir := t.TempDir()
				s, err := New(dir)
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				path := filepath.Join(dir, "Fixture.txt")
				if err := os.WriteFile(path, []byte(fixture.content), 0o644); err != nil {
					t.Fatalf("write fixture: %v", err)
				}
				loaded, err := s.Load("Fixture")
				if err != nil {
					t.Fatalf("Load: %v", err)
				}
				if !loaded.ReadOnly() {
					t.Fatal("fixture is not read-only")
				}

				if _, err := s.AddEntry("Fixture", loaded.Etag, "2026-12-12", -100, "New"); !errors.Is(err, ErrReadOnly) {
					t.Errorf("AddEntry error = %v, want ErrReadOnly", err)
				}
				assertFileContent(t, path, fixture.content)
			})
		}
	})
}
