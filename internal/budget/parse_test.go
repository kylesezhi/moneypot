package budget

import (
	"slices"
	"strings"
	"testing"
)

type wantWarning struct {
	line     int
	contains string
}

func checkWarnings(t *testing.T, got []Warning, want []wantWarning) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d warnings %v, want %d %v", len(got), got, len(want), want)
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			if g.Line == w.line && strings.Contains(g.Message, w.contains) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing warning on line %d containing %q in %v", w.line, w.contains, got)
		}
	}
}

func TestParseEntries(t *testing.T) {
	t.Parallel()

	longNote := strings.Repeat("a", maxNoteRunes+1)

	tests := []struct {
		name         string
		lines        []string
		currency     Currency
		want         []Entry
		wantWarnings []wantWarning
	}{
		{
			name:     "negative amount",
			lines:    []string{"2026-12-09  -145.00  Linen rentals"},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"}},
		},
		{
			name:     "positive amount",
			lines:    []string{"2026-12-10  +210.00  Refund"},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-10", Amount: 21000, Note: "Refund"}},
		},
		{
			name:     "empty note",
			lines:    []string{"2026-12-10  -210.00"},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-10", Amount: -21000}},
		},
		{
			name:     "spaces in note",
			lines:    []string{"2026-12-10  -210.00  Bakery   cake  with  spaces"},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-10", Amount: -21000, Note: "Bakery   cake  with  spaces"}},
		},
		{
			name:     "extra whitespace",
			lines:    []string{"\t2026-12-09   -145.00\t\tLunch  "},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Lunch"}},
		},
		{
			name:     "CLP whole amount",
			lines:    []string{"2026-12-09  -11200  Rent"},
			currency: CLP,
			want:     []Entry{{Index: 0, Date: "2026-12-09", Amount: -11200, Note: "Rent"}},
		},
		{
			name:     "skips headers blanks and comments",
			lines:    []string{"max: 1250.00", "", "# comment", "currency: USD", "2026-12-09  -1.00  X"},
			currency: USD,
			want:     []Entry{{Index: 0, Date: "2026-12-09", Amount: -100, Note: "X"}},
		},
		{
			name:     "indexes skip malformed lines",
			lines:    []string{"2026-12-09  -1.00  First", "2026-02-30  -2.00  Bad", "2026-12-11  -3.00  Third"},
			currency: USD,
			want: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -100, Note: "First"},
				{Index: 1, Date: "2026-12-11", Amount: -300, Note: "Third"},
			},
			wantWarnings: []wantWarning{{line: 2, contains: "invalid date"}},
		},
		{
			name:         "bad date",
			lines:        []string{"2026-02-30  -1.00  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid date"}},
		},
		{
			name:         "non-leap leap day",
			lines:        []string{"2025-02-29  -1.00  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid date"}},
		},
		{
			name:         "zero amount",
			lines:        []string{"2026-12-09  0.00  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "must not be zero"}},
		},
		{
			name:         "negative zero amount",
			lines:        []string{"2026-12-09  -0.00  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "must not be zero"}},
		},
		{
			name:         "over-precision USD",
			lines:        []string{"2026-12-09  -1.234  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid amount"}},
		},
		{
			name:         "over-precision CLP",
			lines:        []string{"2026-12-09  -1.5  X"},
			currency:     CLP,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid amount"}},
		},
		{
			name:         "garbage line",
			lines:        []string{"not an entry"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid date"}},
		},
		{
			name:         "missing amount",
			lines:        []string{"2026-12-09"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "expected date, amount"}},
		},
		{
			name:         "amount overflow",
			lines:        []string{"2026-12-09  -92233720368547758.09  X"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid amount"}},
		},
		{
			name:         "note too long",
			lines:        []string{"2026-12-09  -1.00  " + longNote},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid note"}},
		},
		{
			name:         "note control character",
			lines:        []string{"2026-12-09  -1.00  bad\tnote"},
			currency:     USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid note"}},
		},
		{
			name:     "invalid currency parses amount leniently",
			lines:    []string{"2026-12-09  -1.234  More precise"},
			currency: "",
			want:     []Entry{{Index: 0, Date: "2026-12-09", Amount: -1234, Note: "More precise"}},
		},
		{
			name:         "invalid currency still validates dates",
			lines:        []string{"2026-02-30  -1.00  X"},
			currency:     "",
			wantWarnings: []wantWarning{{line: 1, contains: "invalid date"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			entries, warnings := parseEntries(tt.lines, tt.currency)
			if !slices.Equal(entries, tt.want) {
				t.Errorf("entries = %+v, want %+v", entries, tt.want)
			}
			checkWarnings(t, warnings, tt.wantWarnings)
		})
	}
}

func TestParseHeaders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		lines        []string
		wantMax      int64
		wantCurrency Currency
		wantWarnings []wantWarning
	}{
		{
			name:         "clean USD",
			lines:        []string{"max: 1250.00", "currency: USD"},
			wantMax:      125000,
			wantCurrency: USD,
		},
		{
			name:         "clean CLP",
			lines:        []string{"max: 600000", "currency: CLP"},
			wantMax:      600000,
			wantCurrency: CLP,
		},
		{
			name:         "spaces around key and value",
			lines:        []string{"  max :  1250.00  ", " currency : USD "},
			wantMax:      125000,
			wantCurrency: USD,
		},
		{
			name:         "explicit plus",
			lines:        []string{"max: +4", "currency: USD"},
			wantMax:      400,
			wantCurrency: USD,
		},
		{
			name:         "blank and comment lines",
			lines:        []string{"", "# a comment", "max: 1250.00", "currency: USD"},
			wantMax:      125000,
			wantCurrency: USD,
		},
		{
			name:         "entry lines are not headers",
			lines:        []string{"max: 1250.00", "currency: USD", "2026-12-09  -145.00  Lunch: tacos"},
			wantMax:      125000,
			wantCurrency: USD,
		},
		{
			name:         "missing max",
			lines:        []string{"currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 0, contains: `missing required "max"`}},
		},
		{
			name:         "missing currency",
			lines:        []string{"max: 1250.00"},
			wantWarnings: []wantWarning{{line: 0, contains: `missing required "currency"`}},
		},
		{
			name:  "both missing",
			lines: nil,
			wantWarnings: []wantWarning{
				{line: 0, contains: `missing required "currency"`},
				{line: 0, contains: `missing required "max"`},
			},
		},
		{
			name:         "unknown key",
			lines:        []string{"max: 1250.00", "currency: USD", "notes: hello"},
			wantMax:      125000,
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 3, contains: `unknown header "notes"`}},
		},
		{
			name:         "duplicate max keeps first",
			lines:        []string{"max: 1250.00", "max: 100.00", "currency: USD"},
			wantMax:      125000,
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 2, contains: `duplicate "max"`}},
		},
		{
			name:         "duplicate currency keeps first",
			lines:        []string{"max: 1250.00", "currency: USD", "currency: CLP"},
			wantMax:      125000,
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 3, contains: `duplicate "currency"`}},
		},
		{
			name:         "bad number",
			lines:        []string{"max: nope", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid max"}},
		},
		{
			name:         "empty max value",
			lines:        []string{"max:", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid max"}},
		},
		{
			name:         "zero max",
			lines:        []string{"max: 0.00", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "greater than zero"}},
		},
		{
			name:         "negative max",
			lines:        []string{"max: -10.00", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "greater than zero"}},
		},
		{
			name:         "bad currency",
			lines:        []string{"max: 100.00", "currency: EUR"},
			wantWarnings: []wantWarning{{line: 2, contains: `invalid currency "EUR"`}},
		},
		{
			name:  "bad currency and bad max",
			lines: []string{"max: nope", "currency: EUR"},
			wantWarnings: []wantWarning{
				{line: 1, contains: "invalid max"},
				{line: 2, contains: `invalid currency "EUR"`},
			},
		},
		{
			name:         "over-precision max USD",
			lines:        []string{"max: 1250.000", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "not valid for USD"}},
		},
		{
			name:         "over-precision max CLP",
			lines:        []string{"max: 1.5", "currency: CLP"},
			wantCurrency: CLP,
			wantWarnings: []wantWarning{{line: 1, contains: "not valid for CLP"}},
		},
		{
			name:         "max overflow",
			lines:        []string{"max: 92233720368547758.08", "currency: USD"},
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 1, contains: "invalid max"}},
		},
		{
			name:         "unknown key line number after comments",
			lines:        []string{"", "# comment", "max: 1250.00", "currency: USD", "", "extra: x"},
			wantMax:      125000,
			wantCurrency: USD,
			wantWarnings: []wantWarning{{line: 6, contains: `unknown header "extra"`}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fields, warnings := parseHeaders(tt.lines)
			if fields.max != tt.wantMax {
				t.Errorf("max = %d, want %d", fields.max, tt.wantMax)
			}
			if fields.currency != tt.wantCurrency {
				t.Errorf("currency = %q, want %q", fields.currency, tt.wantCurrency)
			}
			checkWarnings(t, warnings, tt.wantWarnings)
		})
	}
}
