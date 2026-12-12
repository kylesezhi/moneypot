// Package store persists budgets as one plain-text file per budget inside a
// data directory. All file access goes through a Store, which serializes writes
// and resolves user-supplied names case-insensitively.
package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"moneypot/internal/budget"
)

// txtExt is the extension used for budget files.
const txtExt = ".txt"

// Sentinel errors returned by Store. Callers can test them with errors.Is and
// map them to API error codes.
var (
	// ErrNotFound is returned when no budget file matches the requested name.
	ErrNotFound = errors.New("budget not found")

	// ErrAlreadyExists is returned when a create or rename would collide with
	// an existing budget, compared case-insensitively.
	ErrAlreadyExists = errors.New("budget already exists")

	// ErrStale is returned when a mutation's If-Match etag does not match the
	// current file contents.
	ErrStale = errors.New("budget changed since it was loaded")

	// ErrReadOnly is returned when a content write is attempted on a budget
	// that has parse warnings or header errors.
	ErrReadOnly = errors.New("budget is read-only")

	// ErrInvalid is returned when input fails validation.
	ErrInvalid = errors.New("invalid input")

	// ErrTooLarge is returned when a budget file exceeds the 1 MB limit.
	ErrTooLarge = errors.New("budget file too large")

	// ErrAmbiguous is returned when a name matches more than one file, which
	// can happen on case-sensitive filesystems with case-variant names.
	ErrAmbiguous = errors.New("ambiguous budget name")
)

// Store is a directory of budget files. The mutex serializes writes; reads may
// proceed without it because every request re-reads the file from disk.
type Store struct {
	dir string
	mu  sync.Mutex
}

// New creates a store rooted at dir, creating the directory if it does not
// exist. An existing directory is reused.
func New(dir string) (*Store, error) {
	if dir == "" {
		return nil, fmt.Errorf("%w: data directory is empty", ErrInvalid)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data directory %q: %w", dir, err)
	}
	return &Store{dir: dir}, nil
}

// resolvePath maps a user-supplied budget name to an existing budget file. It
// considers only immediate *.txt children, ignoring dotfiles, directories
// (including archive/), and other extensions. Matching is case-insensitive and
// a trailing ".txt" on the supplied name is optional; the returned canonical
// name is the on-disk spelling without the extension.
func (s *Store) resolvePath(name string) (path, canonical string, err error) {
	base, err := budget.ValidateName(name)
	if err != nil {
		return "", "", fmt.Errorf("%w: %s", ErrInvalid, err)
	}
	base = trimTxt(base)
	if base == "" {
		return "", "", fmt.Errorf("%w: budget name is empty", ErrInvalid)
	}

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return "", "", fmt.Errorf("read data directory %q: %w", s.dir, err)
	}

	var matches []os.DirEntry
	for _, entry := range entries {
		fileBase, ok := budgetFileBase(entry)
		if !ok || !strings.EqualFold(fileBase, base) {
			continue
		}
		matches = append(matches, entry)
	}

	switch len(matches) {
	case 0:
		return "", "", fmt.Errorf("%w: %q", ErrNotFound, base)
	case 1:
		canonical, _ = budgetFileBase(matches[0])
		return filepath.Join(s.dir, matches[0].Name()), canonical, nil
	default:
		return "", "", fmt.Errorf("%w: %q matches %d files", ErrAmbiguous, base, len(matches))
	}
}

// budgetFileBase returns the budget name for an immediate *.txt file. It
// reports false for directories, dotfiles, and non-.txt entries.
func budgetFileBase(entry os.DirEntry) (string, bool) {
	name := entry.Name()
	if entry.IsDir() || strings.HasPrefix(name, ".") {
		return "", false
	}
	if len(name) <= len(txtExt) || !strings.EqualFold(name[len(name)-len(txtExt):], txtExt) {
		return "", false
	}
	return trimTxt(name), true
}

// trimTxt removes a trailing ".txt" in any case. It leaves names without the
// extension unchanged.
func trimTxt(name string) string {
	if len(name) >= len(txtExt) && strings.EqualFold(name[len(name)-len(txtExt):], txtExt) {
		return name[:len(name)-len(txtExt)]
	}
	return name
}
