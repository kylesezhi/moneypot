package store

import (
	"errors"
	"fmt"
	"path/filepath"

	"moneypot/internal/budget"
)

// Create writes a new budget file with the canonical empty header and returns
// the created budget with its etag and mtime. max is in minor units for
// currency and must be positive. Currency must be USD or CLP. Names are trimmed
// and validated, a trailing ".txt" is accepted and stripped, and uniqueness is
// enforced case-insensitively. The file is written atomically, so a failed
// create leaves no partial file.
func (s *Store) Create(name string, max int64, currency budget.Currency) (budget.Budget, error) {
	canonical, err := budget.ValidateName(name)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("%w: %s", ErrInvalid, err)
	}
	canonical = trimTxt(canonical)
	if canonical == "" {
		return budget.Budget{}, fmt.Errorf("%w: budget name is empty", ErrInvalid)
	}

	if !currency.Valid() {
		return budget.Budget{}, fmt.Errorf("%w: invalid currency %q (expected USD or CLP)", ErrInvalid, currency)
	}
	if max <= 0 {
		return budget.Budget{}, fmt.Errorf("%w: max must be greater than zero", ErrInvalid)
	}

	// Render the canonical empty file before taking the lock; invalid values
	// are rejected above, so this only guards against future changes.
	data, err := budget.Render(budget.Budget{
		Name:     canonical,
		Max:      max,
		Currency: currency,
	})
	if err != nil {
		return budget.Budget{}, fmt.Errorf("%w: %s", ErrInvalid, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check uniqueness while holding the lock so concurrent creates of the
	// same name cannot both succeed.
	if _, _, err := s.resolvePath(canonical); err == nil {
		return budget.Budget{}, fmt.Errorf("%w: %q", ErrAlreadyExists, canonical)
	} else if !errors.Is(err, ErrNotFound) {
		return budget.Budget{}, err
	}

	path := filepath.Join(s.dir, canonical+txtExt)
	if _, err := s.writeFile(path, data); err != nil {
		return budget.Budget{}, err
	}

	return s.loadFile(path, canonical)
}
