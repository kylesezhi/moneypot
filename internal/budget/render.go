package budget

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// Render returns the canonical file representation of b: the max and currency
// headers, a blank line, then every entry sorted by date ascending. Equal dates
// keep their original relative order. Output uses LF line endings, two spaces
// between fields, canonical decimal amounts, and trimmed notes. Comments and
// other formatting from the source file are not preserved.
//
// Render refuses to write a budget that still has warnings, because doing so
// would silently drop the lines those warnings describe.
func Render(b Budget) ([]byte, error) {
	if len(b.Warnings) > 0 {
		return nil, fmt.Errorf("render budget %q: budget has %d warnings", b.Name, len(b.Warnings))
	}
	if !b.Currency.Valid() {
		return nil, fmt.Errorf("render budget %q: invalid currency %q", b.Name, b.Currency)
	}
	if b.Max <= 0 {
		return nil, fmt.Errorf("render budget %q: max must be greater than zero", b.Name)
	}

	// Sort a copy so rendering does not reorder the caller's entries.
	entries := make([]Entry, len(b.Entries))
	copy(entries, b.Entries)
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Date < entries[j].Date
	})

	exponent := b.Currency.Exponent()

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "max: %s\n", FormatMinor(b.Max, exponent))
	fmt.Fprintf(&buf, "currency: %s\n\n", b.Currency)

	for _, entry := range entries {
		buf.WriteString(entry.Date)
		buf.WriteString("  ")
		buf.WriteString(FormatMinor(entry.Amount, exponent))
		if note := strings.TrimSpace(entry.Note); note != "" {
			buf.WriteString("  ")
			buf.WriteString(note)
		}
		buf.WriteByte('\n')
	}

	return buf.Bytes(), nil
}
