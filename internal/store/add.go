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

	writable, err := s.loadForWrite(name, ifMatch)
	if err != nil {
		return budget.Budget{}, err
	}

	entry, err := validateEntry(date, amount, note)
	if err != nil {
		return budget.Budget{}, err
	}
	entry.Index = len(writable.current.Entries)
	writable.current.Entries = append(writable.current.Entries, entry)

	data, err := budget.Render(writable.current)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("render budget %q: %w", writable.name, err)
	}
	if _, err := s.writeFile(writable.path, data); err != nil {
		return budget.Budget{}, err
	}

	return s.loadFile(writable.path, writable.name)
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
