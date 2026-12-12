package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"moneypot/internal/budget"
)

// maxFileSize is the largest budget file the store will read.
const maxFileSize = 1 << 20 // 1 MiB

// Load returns one budget by name, along with its canonical name, entry
// indexes, warnings, mtime, and content-hash etag. Names resolve
// case-insensitively and may omit or include the .txt extension. Files larger
// than 1 MiB are rejected with ErrTooLarge.
func (s *Store) Load(name string) (budget.Budget, error) {
	path, canonical, err := s.resolvePath(name)
	if err != nil {
		return budget.Budget{}, err
	}
	return s.loadFile(path, canonical)
}

// loadFile reads and parses one budget file. The caller supplies the canonical
// budget name, which is used rather than the on-disk filename. Mutations call
// this while holding s.mu so the subsequent write cannot race another writer.
func (s *Store) loadFile(path, name string) (budget.Budget, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return budget.Budget{}, fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	if err != nil {
		return budget.Budget{}, fmt.Errorf("stat budget %q: %w", path, err)
	}
	if info.Size() > maxFileSize {
		return budget.Budget{}, fmt.Errorf("%w: %q is %d bytes (limit %d)", ErrTooLarge, name, info.Size(), maxFileSize)
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return budget.Budget{}, fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	if err != nil {
		return budget.Budget{}, fmt.Errorf("read budget %q: %w", path, err)
	}
	// Re-check after reading in case the file grew between stat and read.
	if len(data) > maxFileSize {
		return budget.Budget{}, fmt.Errorf("%w: %q is %d bytes (limit %d)", ErrTooLarge, name, len(data), maxFileSize)
	}

	parsed, err := budget.Parse(bytes.NewReader(data), name)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("parse budget %q: %w", path, err)
	}
	parsed.UpdatedAt = info.ModTime()
	parsed.Etag = etag(data)

	return parsed, nil
}
