package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"moneypot/internal/budget"
)

// Update applies a max change, a rename, or both to a budget.
//
// A max change rewrites file content, so it requires a clean parse and a
// matching ifMatch etag and rejects read-only budgets. A rename is an atomic
// file move that works even for read-only budgets and does not need an etag.
// Combined updates are applied under one lock: the new content is written
// first, then the file is moved, with the original content restored if the move
// fails. Superseded ".txt" extensions are stripped from newName, case-only
// renames are allowed, and collisions are rejected case-insensitively.
func (s *Store) Update(name, ifMatch string, newName *string, max *int64) (budget.Budget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sourcePath, canonical, err := s.resolvePath(name)
	if err != nil {
		return budget.Budget{}, err
	}

	current, err := s.loadFile(sourcePath, canonical)
	if err != nil {
		return budget.Budget{}, err
	}

	if max != nil {
		if current.ReadOnly() {
			return budget.Budget{}, fmt.Errorf("%w: %q has %d parse warnings", ErrReadOnly, canonical, len(current.Warnings))
		}
		if current.Etag != ifMatch {
			return budget.Budget{}, fmt.Errorf("%w: expected %q, got %q", ErrStale, current.Etag, ifMatch)
		}
		if *max <= 0 {
			return budget.Budget{}, fmt.Errorf("%w: max must be greater than zero", ErrInvalid)
		}
	}

	destPath, destName := sourcePath, canonical
	if newName != nil {
		destPath, destName, err = s.resolveRenameDestination(sourcePath, canonical, *newName)
		if err != nil {
			return budget.Budget{}, err
		}
	}
	renaming := destPath != sourcePath

	if max == nil && !renaming {
		return current, nil
	}

	// Keep the original bytes when both changes are requested so a failed move
	// can roll the content back.
	var original []byte
	if max != nil && renaming {
		original, err = os.ReadFile(sourcePath)
		if err != nil {
			return budget.Budget{}, fmt.Errorf("read budget %q: %w", sourcePath, err)
		}
	}

	if max != nil {
		current.Max = *max
		data, err := budget.Render(current)
		if err != nil {
			return budget.Budget{}, fmt.Errorf("render budget %q: %w", canonical, err)
		}
		if _, err := s.writeFile(sourcePath, data); err != nil {
			return budget.Budget{}, err
		}
	}

	if renaming {
		if err := os.Rename(sourcePath, destPath); err != nil {
			if original != nil {
				_, _ = s.writeFile(sourcePath, original)
			}
			return budget.Budget{}, fmt.Errorf("rename budget %q to %q: %w", canonical, destName, err)
		}
		syncDir(s.dir)
	}

	return s.loadFile(destPath, destName)
}

// resolveRenameDestination validates newName and returns the destination path
// and canonical name. It allows a case-only rename of the source itself and
// rejects collisions with another budget or a non-budget directory entry.
func (s *Store) resolveRenameDestination(sourcePath, sourceName, newName string) (string, string, error) {
	destName, err := budget.ValidateName(newName)
	if err != nil {
		return "", "", fmt.Errorf("%w: %s", ErrInvalid, err)
	}
	destName = trimTxt(destName)
	if destName == "" {
		return "", "", fmt.Errorf("%w: budget name is empty", ErrInvalid)
	}
	destPath := filepath.Join(s.dir, destName+txtExt)

	if destName == sourceName {
		return destPath, destName, nil
	}

	resolvedPath, resolvedName, err := s.resolvePath(destName)
	switch {
	case err == nil:
		if resolvedPath != sourcePath {
			return "", "", fmt.Errorf("%w: %q", ErrAlreadyExists, resolvedName)
		}
		// The name resolved back to the source: a case-only rename.
	case !errors.Is(err, ErrNotFound):
		return "", "", err
	}

	// A directory (or other non-budget entry) at the exact destination also
	// blocks the move.
	if destInfo, statErr := os.Lstat(destPath); statErr == nil {
		sourceInfo, err := os.Lstat(sourcePath)
		if err != nil {
			return "", "", fmt.Errorf("stat budget %q: %w", sourcePath, err)
		}
		if !os.SameFile(sourceInfo, destInfo) {
			return "", "", fmt.Errorf("%w: %q", ErrAlreadyExists, destName)
		}
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return "", "", fmt.Errorf("stat destination %q: %w", destPath, statErr)
	}

	return destPath, destName, nil
}
