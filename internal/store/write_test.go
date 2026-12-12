package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testEtag computes the expected validator independently of the implementation.
func testEtag(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func TestAtomicWrite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	path := filepath.Join(dir, "Groceries.txt")
	original := []byte("max: 10.00\ncurrency: USD\n\n2026-12-09  -1.00  Coffee\n")
	updated := []byte("max: 20.00\ncurrency: USD\n\n2026-12-09  -2.00  Tea\n")

	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatalf("seed target: %v", err)
	}

	originalEtag, err := s.writeFile(path, original)
	if err != nil {
		t.Fatalf("write original: %v", err)
	}
	if want := testEtag(original); originalEtag != want {
		t.Errorf("etag = %q, want %q", originalEtag, want)
	}

	// Rewriting identical bytes must not change the validator.
	stableEtag, err := s.writeFile(path, original)
	if err != nil {
		t.Fatalf("rewrite original: %v", err)
	}
	if stableEtag != originalEtag {
		t.Errorf("etag for identical bytes changed: %q -> %q", originalEtag, stableEtag)
	}

	updatedEtag, err := s.writeFile(path, updated)
	if err != nil {
		t.Fatalf("write updated: %v", err)
	}
	if updatedEtag == originalEtag {
		t.Errorf("etag did not change with content: %q", updatedEtag)
	}
	if want := testEtag(updated); updatedEtag != want {
		t.Errorf("etag = %q, want %q", updatedEtag, want)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if !bytes.Equal(got, updated) {
		t.Errorf("target content = %q, want %q", got, updated)
	}

	assertNoTempFiles(t, dir)
}

func TestAtomicWriteCleansUpOnFailure(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// A non-empty directory at the target path makes the rename fail.
	target := filepath.Join(dir, "Blocked.txt")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "keep"), []byte("keep"), 0o644); err != nil {
		t.Fatalf("seed target directory: %v", err)
	}

	if _, err := s.writeFile(target, []byte("data")); err == nil {
		t.Fatal("writeFile over a directory succeeded, want error")
	}

	assertNoTempFiles(t, dir)

	// The failed rename must not have altered the target directory.
	if _, err := os.Stat(filepath.Join(target, "keep")); err != nil {
		t.Errorf("target contents changed after failed write: %v", err)
	}
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".moneypot-") || strings.HasSuffix(name, ".tmp") {
			t.Errorf("temporary file left behind: %q", name)
		}
	}
}
