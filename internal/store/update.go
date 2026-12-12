package store

import (
	"fmt"

	"moneypot/internal/budget"
)

// EntryPatch is a partial update to an entry. A nil field keeps the entry's
// existing value.
type EntryPatch struct {
	Date   *string `json:"date,omitempty"`
	Amount *int64  `json:"amount,omitempty"`
	Note   *string `json:"note,omitempty"`
}

// UpdateEntry patches the entry at the given file-order index. Unspecified
// fields keep their existing values, so a credit keeps its sign unless Amount
// is explicitly replaced. The merged entry is validated and the budget is
// re-rendered sorted by date, atomically written, and returned with its new
// etag and indexes. A negative or out-of-range index returns ErrNotFound.
//
// Like AddEntry, the mutation holds the store lock, re-reads the file, and
// enforces the read-only and If-Match rules.
func (s *Store) UpdateEntry(name, ifMatch string, index int, patch EntryPatch) (budget.Budget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	writable, err := s.loadForWrite(name, ifMatch)
	if err != nil {
		return budget.Budget{}, err
	}
	if index < 0 || index >= len(writable.current.Entries) {
		return budget.Budget{}, fmt.Errorf("%w: entry %d", ErrNotFound, index)
	}

	existing := writable.current.Entries[index]
	date, amount, note := existing.Date, existing.Amount, existing.Note
	if patch.Date != nil {
		date = *patch.Date
	}
	if patch.Amount != nil {
		amount = *patch.Amount
	}
	if patch.Note != nil {
		note = *patch.Note
	}

	entry, err := validateEntry(date, amount, note)
	if err != nil {
		return budget.Budget{}, err
	}
	entry.Index = index
	writable.current.Entries[index] = entry

	data, err := budget.Render(writable.current)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("render budget %q: %w", writable.name, err)
	}
	if _, err := s.writeFile(writable.path, data); err != nil {
		return budget.Budget{}, err
	}

	return s.loadFile(writable.path, writable.name)
}
