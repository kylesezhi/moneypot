package budget

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParseFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		input        string
		wantMax      int64
		wantCurrency Currency
		wantEntries  []Entry
		wantWarnings []wantWarning
	}{
		{
			name: "BOM and CRLF",
			input: "\ufeffmax: 1250.00\r\ncurrency: USD\r\n\r\n" +
				"2026-12-09  -145.00  Linen rentals\r\n" +
				"2026-12-10  -210.00  Bakery cake\r\n",
			wantMax:      125000,
			wantCurrency: USD,
			wantEntries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"},
				{Index: 1, Date: "2026-12-10", Amount: -21000, Note: "Bakery cake"},
			},
		},
		{
			name:         "LF",
			input:        "max: 600000\ncurrency: CLP\n\n2026-12-09  -11200  Rent\n",
			wantMax:      600000,
			wantCurrency: CLP,
			wantEntries:  []Entry{{Index: 0, Date: "2026-12-09", Amount: -11200, Note: "Rent"}},
		},
		{
			name: "comments and blank lines",
			input: "# first comment\nmax: 1250.00\n\n" +
				"currency: USD\n   \n# middle comment\n" +
				"2026-12-09  -145.00  Lunch\n",
			wantMax:      125000,
			wantCurrency: USD,
			wantEntries:  []Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Lunch"}},
		},
		{
			name:  "comment-only file",
			input: "# nothing but comments\n# and another\n",
			wantWarnings: []wantWarning{
				{line: 0, contains: `missing required "currency"`},
				{line: 0, contains: `missing required "max"`},
			},
		},
		{
			name:  "empty file",
			input: "",
			wantWarnings: []wantWarning{
				{line: 0, contains: `missing required "currency"`},
				{line: 0, contains: `missing required "max"`},
			},
		},
		{
			name: "entries before headers",
			input: "2026-12-09  -145.00  First\n" +
				"max: 1250.00\n" +
				"currency: USD\n" +
				"2026-12-10  -10.00  Second\n",
			wantMax:      125000,
			wantCurrency: USD,
			wantEntries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "First"},
				{Index: 1, Date: "2026-12-10", Amount: -1000, Note: "Second"},
			},
		},
		{
			name:        "entries without headers",
			input:       "2026-12-09  -145.00  First\n",
			wantEntries: []Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "First"}},
			wantWarnings: []wantWarning{
				{line: 0, contains: `missing required "currency"`},
				{line: 0, contains: `missing required "max"`},
			},
		},
		{
			name: "malformed line after valid entries",
			input: "max: 1250.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  -145.00  Good\n" +
				"2026-02-30  -10.00  Bad date\n" +
				"2026-12-10  -20.00  Good again\n",
			wantMax:      125000,
			wantCurrency: USD,
			wantEntries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Good"},
				{Index: 1, Date: "2026-12-10", Amount: -2000, Note: "Good again"},
			},
			wantWarnings: []wantWarning{{line: 5, contains: "invalid date"}},
		},
		{
			name: "header order reversed",
			input: "currency: USD\n" +
				"max: 1250.00\n\n" +
				"2026-12-09  -145.00  Lunch\n",
			wantMax:      125000,
			wantCurrency: USD,
			wantEntries:  []Entry{{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Lunch"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(strings.NewReader(tt.input), "Groceries")
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}
			if got.Name != "Groceries" {
				t.Errorf("Name = %q, want %q", got.Name, "Groceries")
			}
			if got.Max != tt.wantMax {
				t.Errorf("Max = %d, want %d", got.Max, tt.wantMax)
			}
			if got.Currency != tt.wantCurrency {
				t.Errorf("Currency = %q, want %q", got.Currency, tt.wantCurrency)
			}
			if !slices.Equal(got.Entries, tt.wantEntries) {
				t.Errorf("Entries = %+v, want %+v", got.Entries, tt.wantEntries)
			}
			if !got.UpdatedAt.IsZero() {
				t.Errorf("UpdatedAt = %v, want zero", got.UpdatedAt)
			}
			checkWarnings(t, got.Warnings, tt.wantWarnings)
			if tt.wantWarnings == nil && got.ReadOnly() {
				t.Error("clean file reported as read-only")
			}
		})
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestParseFileReaderError(t *testing.T) {
	t.Parallel()

	_, err := Parse(failingReader{}, "Groceries")
	if err == nil {
		t.Fatal("Parse with failing reader returned nil error")
	}
}

func TestParseFileLineNumbers(t *testing.T) {
	t.Parallel()

	input := "\ufeff# comment\r\nmax: 1250.00\r\ncurrency: USD\r\n\r\n2026-12-09  -145.00  Good\r\nbad line\r\n"
	got, err := Parse(strings.NewReader(input), "Groceries")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	checkWarnings(t, got.Warnings, []wantWarning{{line: 6, contains: "invalid date"}})
}
