package budget

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		entries []Entry
	}{
		{
			name: "comments CRLF and extra spaces normalize once",
			input: "\ufeff# leading comment\r\n\r\n" +
				"currency: USD\r\n" +
				"max: 1250\r\n" +
				"\r\n" +
				"2026-12-10    -145.5   Bakery cake   \r\n" +
				"2026-12-09\t-1.05\tLunch\r\n" +
				"# trailing comment\r\n",
			want: "max: 1250.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  -1.05  Lunch\n" +
				"2026-12-10  -145.50  Bakery cake\n",
			entries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -105, Note: "Lunch"},
				{Index: 1, Date: "2026-12-10", Amount: -14550, Note: "Bakery cake"},
			},
		},
		{
			name: "equal dates keep their file order",
			input: "max: 100.00\n" +
				"currency: USD\n\n" +
				"2026-12-12  -3.00  Third\n" +
				"2026-12-10  -1.00  First\n" +
				"2026-12-12  -2.00  Second\n",
			want: "max: 100.00\n" +
				"currency: USD\n\n" +
				"2026-12-10  -1.00  First\n" +
				"2026-12-12  -3.00  Third\n" +
				"2026-12-12  -2.00  Second\n",
			entries: []Entry{
				{Index: 0, Date: "2026-12-10", Amount: -100, Note: "First"},
				{Index: 1, Date: "2026-12-12", Amount: -300, Note: "Third"},
				{Index: 2, Date: "2026-12-12", Amount: -200, Note: "Second"},
			},
		},
		{
			name: "signed amounts and empty notes",
			input: "max: 1000.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  +125  Refund\n" +
				"2026-12-10  -145.00\n",
			want: "max: 1000.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  125.00  Refund\n" +
				"2026-12-10  -145.00\n",
			entries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: 12500, Note: "Refund"},
				{Index: 1, Date: "2026-12-10", Amount: -14500},
			},
		},
		{
			name: "CLP whole units",
			input: "currency: CLP\n" +
				"max: 600000\n\n" +
				"2026-12-09  -11200  Rent\n" +
				"2026-12-10  +5000  Deposit\n",
			want: "max: 600000\n" +
				"currency: CLP\n\n" +
				"2026-12-09  -11200  Rent\n" +
				"2026-12-10  5000  Deposit\n",
			entries: []Entry{
				{Index: 0, Date: "2026-12-09", Amount: -11200, Note: "Rent"},
				{Index: 1, Date: "2026-12-10", Amount: 5000, Note: "Deposit"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			parsed, err := Parse(strings.NewReader(tt.input), "Groceries")
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}
			if parsed.ReadOnly() {
				t.Fatalf("input parsed with warnings: %+v", parsed.Warnings)
			}

			rendered, err := Render(parsed)
			if err != nil {
				t.Fatalf("Render returned error: %v", err)
			}
			if string(rendered) != tt.want {
				t.Fatalf("Render output = %q, want %q", rendered, tt.want)
			}

			// Parsing the canonical output must reproduce every entry, including
			// its index and trimmed note.
			reparsed, err := Parse(bytes.NewReader(rendered), "Groceries")
			if err != nil {
				t.Fatalf("Parse of rendered output returned error: %v", err)
			}
			if reparsed.ReadOnly() {
				t.Errorf("rendered output parsed with warnings: %+v", reparsed.Warnings)
			}
			if reparsed.Name != "Groceries" {
				t.Errorf("name after round trip = %q, want %q", reparsed.Name, "Groceries")
			}
			if reparsed.Max != parsed.Max {
				t.Errorf("max after round trip = %d, want %d", reparsed.Max, parsed.Max)
			}
			if reparsed.Currency != parsed.Currency {
				t.Errorf("currency after round trip = %q, want %q", reparsed.Currency, parsed.Currency)
			}
			if !slices.Equal(reparsed.Entries, tt.entries) {
				t.Errorf("entries after round trip = %+v, want %+v", reparsed.Entries, tt.entries)
			}
		})
	}
}

func TestIdempotent(t *testing.T) {
	t.Parallel()

	const messy = "\ufeff# comment\r\n" +
		"currency: USD\r\n" +
		"max: 1250\r\n" +
		"\r\n" +
		"2026-12-12     -250.5   Live jazz trio\r\n" +
		"2026-12-09  -145.00  Linen rentals\r\n" +
		"2026-12-12  -340  Florist deposit\r\n"

	first, err := Parse(strings.NewReader(messy), "Groceries")
	if err != nil {
		t.Fatalf("initial Parse returned error: %v", err)
	}
	wantFileOrder := []Entry{
		{Index: 0, Date: "2026-12-12", Amount: -25050, Note: "Live jazz trio"},
		{Index: 1, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"},
		{Index: 2, Date: "2026-12-12", Amount: -34000, Note: "Florist deposit"},
	}
	if !slices.Equal(first.Entries, wantFileOrder) {
		t.Fatalf("initial entries = %+v, want %+v", first.Entries, wantFileOrder)
	}

	rendered, err := Render(first)
	if err != nil {
		t.Fatalf("initial Render returned error: %v", err)
	}

	wantCanonical := []Entry{
		{Index: 0, Date: "2026-12-09", Amount: -14500, Note: "Linen rentals"},
		{Index: 1, Date: "2026-12-12", Amount: -25050, Note: "Live jazz trio"},
		{Index: 2, Date: "2026-12-12", Amount: -34000, Note: "Florist deposit"},
	}

	second, err := Parse(bytes.NewReader(rendered), "Groceries")
	if err != nil {
		t.Fatalf("second Parse returned error: %v", err)
	}
	if second.ReadOnly() {
		t.Fatalf("canonical output parsed with warnings: %+v", second.Warnings)
	}
	if !slices.Equal(second.Entries, wantCanonical) {
		t.Fatalf("canonical entries = %+v, want %+v", second.Entries, wantCanonical)
	}

	rerendered, err := Render(second)
	if err != nil {
		t.Fatalf("second Render returned error: %v", err)
	}
	if !bytes.Equal(rerendered, rendered) {
		t.Errorf("render is not idempotent:\nfirst  = %q\nsecond = %q", rendered, rerendered)
	}

	third, err := Parse(bytes.NewReader(rerendered), "Groceries")
	if err != nil {
		t.Fatalf("third Parse returned error: %v", err)
	}
	if !slices.Equal(third.Entries, wantCanonical) {
		t.Errorf("entries changed on a second round trip: %+v, want %+v", third.Entries, wantCanonical)
	}
}
