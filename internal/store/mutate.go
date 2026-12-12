package store

import (
	"fmt"

	"moneypot/internal/budget"
)

// writableBudget is a budget that has passed the read-only and etag checks
// required before a content mutation.
type writableBudget struct {
	current budget.Budget
	path    string
	name    string
}

// loadForWrite resolves and loads a budget, then verifies it can be rewritten
// against ifMatch. Callers must hold s.mu so these checks and the later write
// are atomic with respect to other mutations.
func (s *Store) loadForWrite(name, ifMatch string) (writableBudget, error) {
	path, canonical, err := s.resolvePath(name)
	if err != nil {
		return writableBudget{}, err
	}

	current, err := s.loadFile(path, canonical)
	if err != nil {
		return writableBudget{}, err
	}
	if current.ReadOnly() {
		return writableBudget{}, fmt.Errorf("%w: %q has %d parse warnings", ErrReadOnly, canonical, len(current.Warnings))
	}
	if current.Etag != ifMatch {
		return writableBudget{}, fmt.Errorf("%w: expected %q, got %q", ErrStale, current.Etag, ifMatch)
	}

	return writableBudget{current: current, path: path, name: canonical}, nil
}
