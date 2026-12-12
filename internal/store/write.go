package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// writeFile atomically replaces path with data. It writes a temporary file in
// the same directory, fsyncs it, renames it over the target, and then makes a
// best-effort attempt to fsync the directory so the rename survives a crash.
// Temp files are removed if any step fails.
//
// Callers must hold s.mu for the duration of the read-modify-write they are
// performing, so concurrent mutations cannot interleave.
func (s *Store) writeFile(path string, data []byte) (string, error) {
	dir := filepath.Dir(path)

	tmp, err := os.CreateTemp(dir, ".moneypot-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp file for %q: %w", path, err)
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		if !renamed {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o644); err != nil {
		return "", fmt.Errorf("set permissions on temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		return "", fmt.Errorf("write temp file for %q: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		return "", fmt.Errorf("sync temp file for %q: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temp file for %q: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return "", fmt.Errorf("replace %q: %w", path, err)
	}
	renamed = true

	syncDir(dir)

	return etag(data), nil
}

// syncDir makes a best-effort attempt to persist a directory entry change such
// as a rename. Failure is ignored because not every platform supports syncing a
// directory.
func syncDir(dir string) {
	if dirFile, err := os.Open(dir); err == nil {
		_ = dirFile.Sync()
		_ = dirFile.Close()
	}
}

// etag returns the strong content validator for data.
func etag(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}
