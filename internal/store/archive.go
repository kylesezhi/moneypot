package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Archive moves a budget into the archive/ subdirectory. No content is
// rewritten, so read-only budgets can be archived. Repeated archives of the
// same name get -2, -3, ... suffixes before the .txt extension. Archived
// budgets no longer appear in List.
func (s *Store) Archive(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sourcePath, canonical, err := s.resolvePath(name)
	if err != nil {
		return err
	}

	archiveDir := filepath.Join(s.dir, "archive")
	if err := os.MkdirAll(archiveDir, 0o755); err != nil {
		return fmt.Errorf("create archive directory: %w", err)
	}

	destPath, err := nextArchivePath(archiveDir, canonical)
	if err != nil {
		return err
	}
	if err := os.Rename(sourcePath, destPath); err != nil {
		return fmt.Errorf("archive budget %q: %w", canonical, err)
	}
	syncDir(s.dir)
	syncDir(archiveDir)

	return nil
}

// nextArchivePath returns the first unused "name.txt", "name-2.txt", ... path
// in dir.
func nextArchivePath(dir, name string) (string, error) {
	for i := 1; ; i++ {
		base := name
		if i > 1 {
			base = fmt.Sprintf("%s-%d", name, i)
		}
		path := filepath.Join(dir, base+txtExt)
		_, err := os.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return path, nil
		case err != nil:
			return "", fmt.Errorf("check archive path %q: %w", path, err)
		}
	}
}
