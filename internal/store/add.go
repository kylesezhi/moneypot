package store

import (
	"fmt"

	"moneypot/internal/budget"
)

// AddEntry appends an entry to a clean budget. The amount is in minor units and
// may be negative (spend) or positive (credit), but not zero. date and note are
// validated, and note is trimmed. The mutation is performed under the store
// lock: the budget is re-read, rejected if it has warnings or if ifMatch does
// not match its current etag, then rendered canonically and written atomically.
//
// Entries are sorted by date ascending with a stable sort, so an appended entry
// keeps its place after existing entries that share its date. The returned
// budget is re-loaded from disk, so entry indexes reflect the new file order.
func (s *Store) AddEntry(name, ifMatch, date string, amount int64, note string) (budget.Budget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path, canonical, err := s.resolvePath(name)
	if err != nil {
		return budget.Budget{}, err
	}

	current, err := s.loadFile(path, canonical)
	if err != nil {
		return budget.Budget{}, err
	}
	if current.ReadOnly() {
		return budget.Budget{}, fmt.Errorf("%w: %q has %d parse warnings", ErrReadOnly, canonical, len(current.Warnings))
	}
	if current.Etag != ifMatch {
		return budget.Budget{}, fmt.Errorf("%w: expected %q, got %q", ErrStale, current.Etag, ifMatch)
	}

	entry, err := validateEntry(date, amount, note)
	if err != nil {
		return budget.Budget{}, err
	}
	entry.Index = len(current.Entries)
	current.Entries = append(current.Entries, entry)

	data, err := budget.Render(current)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("render budget %q: %w", canonical, err)
	}
	if _, err := s.writeFile(path, data); err != nil {
		return budget.Budget{}, err
	}

	return s.loadFile(path, canonical)
}

// validateEntry validates the mutable fields shared by entry mutations and
// returns a canonical entry with a trimmed note. The Index is left for the
// caller to assign.
func validateEntry(date string, amount int64, note string) (budget.Entry, error) {
	if err := budget.ValidateDate(date); err != nil {
		return budget.Entry{}, fmt.Errorf("%w: %s", ErrInvalid, err)
	}
	if amount == 0 {
		return budget.Entry{}, fmt.Errorf("%w: amount must not be zero", ErrInvalid)
	}
	trimmedNote, err := budget.ValidateNote(note)
	if err != nil {
		return budget.Entry{}, fmt.Errorf("%w: %s", ErrInvalid, err)
	}
	return budget.Entry{Date: date, Amount: amount, Note: trimmedNote}, nil
}
