package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewStore(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "nested", "data")
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New(%q) error: %v", dir, err)
	}
	if s == nil {
		t.Fatal("New returned a nil store")
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat data directory: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("%q is not a directory", dir)
	}

	// Reusing an existing directory is allowed.
	if _, err := New(dir); err != nil {
		t.Fatalf("New on existing directory: %v", err)
	}

	if _, err := New(""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("New(\"\") error = %v, want ErrInvalid", err)
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile := func(name string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("max: 1\ncurrency: USD\n"), 0o644); err != nil {
			t.Fatalf("write %q: %v", name, err)
		}
	}
	makeDir := func(name string) {
		t.Helper()
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatalf("mkdir %q: %v", name, err)
		}
	}

	writeFile("Groceries.txt")
	writeFile("Café 2026.txt")
	writeFile("Dup.txt")
	writeFile("dup.txt")
	writeFile("notes.md")
	writeFile(".hidden.txt")
	makeDir("Folder.txt")
	makeDir("nested")
	writeFile(filepath.Join("nested", "Nested.txt"))

	// Case-variant files collapse into one on case-insensitive filesystems, so
	// the ambiguity case is only meaningful when both files exist separately.
	dupA, err := os.Stat(filepath.Join(dir, "Dup.txt"))
	if err != nil {
		t.Fatalf("stat Dup.txt: %v", err)
	}
	dupB, err := os.Stat(filepath.Join(dir, "dup.txt"))
	if err != nil {
		t.Fatalf("stat dup.txt: %v", err)
	}
	caseSensitive := !os.SameFile(dupA, dupB)

	type testCase struct {
		name     string
		query    string
		wantName string
		wantErr  error
	}

	cases := []testCase{
		{name: "exact", query: "Groceries", wantName: "Groceries"},
		{name: "lowercase", query: "groceries", wantName: "Groceries"},
		{name: "uppercase with extension", query: "GROCERIES.TXT", wantName: "Groceries"},
		{name: "extension", query: "Groceries.txt", wantName: "Groceries"},
		{name: "unicode", query: "café 2026", wantName: "Café 2026"},
		{name: "unicode with extension", query: "CAFÉ 2026.txt", wantName: "Café 2026"},
		{name: "missing", query: "Missing", wantErr: ErrNotFound},
		{name: "non-txt file", query: "notes", wantErr: ErrNotFound},
		{name: "dotfile", query: "hidden", wantErr: ErrNotFound},
		{name: "directory", query: "Folder", wantErr: ErrNotFound},
		{name: "nested file", query: "Nested", wantErr: ErrNotFound},
		{name: "path separator", query: "a/b", wantErr: ErrInvalid},
		{name: "empty", query: "", wantErr: ErrInvalid},
	}
	if caseSensitive {
		cases = append(cases, testCase{name: "ambiguous", query: "dup", wantErr: ErrAmbiguous})
	}

	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path, canonical, err := s.resolvePath(tc.query)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("resolvePath(%q) error = %v, want %v", tc.query, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolvePath(%q) error: %v", tc.query, err)
			}

			wantPath := filepath.Join(dir, tc.wantName+txtExt)
			if path != wantPath {
				t.Errorf("resolvePath(%q) path = %q, want %q", tc.query, path, wantPath)
			}
			if canonical != tc.wantName {
				t.Errorf("resolvePath(%q) canonical = %q, want %q", tc.query, canonical, tc.wantName)
			}
		})
	}
}
