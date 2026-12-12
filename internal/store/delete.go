package store

import (
	"fmt"

	"moneypot/internal/budget"
)

// DeleteEntry removes the entry at the given file-order index. The mutation
// holds the store lock and enforces the same read-only and If-Match rules as
// the other content writes. A negative or out-of-range index returns
// ErrNotFound. The budget is re-rendered, atomically written, and returned with
// its new etag and indexes.
func (s *Store) DeleteEntry(name, ifMatch string, index int) (budget.Budget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	writable, err := s.loadForWrite(name, ifMatch)
	if err != nil {
		return budget.Budget{}, err
	}
	if index < 0 || index >= len(writable.current.Entries) {
		return budget.Budget{}, fmt.Errorf("%w: entry %d", ErrNotFound, index)
	}

	writable.current.Entries = append(writable.current.Entries[:index], writable.current.Entries[index+1:]...)

	data, err := budget.Render(writable.current)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("render budget %q: %w", writable.name, err)
	}
	if _, err := s.writeFile(writable.path, data); err != nil {
		return budget.Budget{}, err
	}

	return s.loadFile(writable.path, writable.name)
}
