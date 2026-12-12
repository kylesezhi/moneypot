package budget

import (
	"slices"
	"strings"
	"testing"
)

func TestRenderPlanExample(t *testing.T) {
	t.Parallel()

	const input = "max: 1250.00\n" +
		"currency: USD\n\n" +
		"2026-12-09  -145.00  Linen rentals\n" +
		"2026-12-10  -210.00  Bakery cake\n" +
		"2026-12-11  -390.00  Wine case\n" +
		"2026-12-12  -250.00  Live jazz trio\n" +
		"2026-12-12  -340.00  Florist deposit\n"

	b, err := Parse(strings.NewReader(input), "Groceries")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	got, err := Render(b)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if string(got) != input {
		t.Errorf("Render output = %q, want %q", got, input)
	}
}

func TestRenderStableSort(t *testing.T) {
	t.Parallel()

	b := Budget{
		Name:     "Groceries",
		Max:      125000,
		Currency: USD,
		Entries: []Entry{
			{Index: 0, Date: "2026-12-12", Amount: -1000, Note: "First same date"},
			{Index: 1, Date: "2026-12-10", Amount: -2000, Note: "Earlier"},
			{Index: 2, Date: "2026-12-12", Amount: -3000, Note: "Second same date"},
		},
	}

	want := "max: 1250.00\n" +
		"currency: USD\n\n" +
		"2026-12-10  -20.00  Earlier\n" +
		"2026-12-12  -10.00  First same date\n" +
		"2026-12-12  -30.00  Second same date\n"

	got, err := Render(b)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if string(got) != want {
		t.Errorf("Render output = %q, want %q", got, want)
	}

	// Rendering must not reorder the caller's slice.
	wantOrder := []string{"2026-12-12", "2026-12-10", "2026-12-12"}
	gotOrder := make([]string, len(b.Entries))
	for i, entry := range b.Entries {
		gotOrder[i] = entry.Date
	}
	if !slices.Equal(gotOrder, wantOrder) {
		t.Errorf("Render mutated entries: dates %v, want %v", gotOrder, wantOrder)
	}
}

func TestRenderCanonicalDecimals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		max  int64
		cur  Currency
		ent  []Entry
		want string
	}{
		{
			name: "USD whole and fractional",
			max:  125000,
			cur:  USD,
			ent: []Entry{
				{Date: "2026-12-09", Amount: 1250, Note: "Whole dollars"},
				{Date: "2026-12-10", Amount: -150, Note: "One decimal"},
				{Date: "2026-12-11", Amount: 5, Note: "Cents only"},
			},
			want: "max: 1250.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  12.50  Whole dollars\n" +
				"2026-12-10  -1.50  One decimal\n" +
				"2026-12-11  0.05  Cents only\n",
		},
		{
			name: "CLP whole units",
			max:  600000,
			cur:  CLP,
			ent: []Entry{
				{Date: "2026-12-09", Amount: -11200, Note: "Rent"},
			},
			want: "max: 600000\n" +
				"currency: CLP\n\n" +
				"2026-12-09  -11200  Rent\n",
		},
		{
			name: "notes trimmed and empty notes omitted",
			max:  1000,
			cur:  USD,
			ent: []Entry{
				{Date: "2026-12-09", Amount: -100, Note: "  spaced  out  "},
				{Date: "2026-12-10", Amount: -200, Note: "   "},
			},
			want: "max: 10.00\n" +
				"currency: USD\n\n" +
				"2026-12-09  -1.00  spaced  out\n" +
				"2026-12-10  -2.00\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			b := Budget{Name: tt.name, Max: tt.max, Currency: tt.cur, Entries: tt.ent}
			got, err := Render(b)
			if err != nil {
				t.Fatalf("Render returned error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("Render output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderRefusesWarnings(t *testing.T) {
	t.Parallel()

	b := Budget{
		Name:     "Groceries",
		Max:      125000,
		Currency: USD,
		Warnings: []Warning{{Line: 4, Message: "invalid date"}},
	}

	got, err := Render(b)
	if err == nil {
		t.Fatal("Render with warnings returned nil error")
	}
	if got != nil {
		t.Errorf("Render with warnings returned %q, want nil", got)
	}
}

func TestRenderRejectsInvalidHeaders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		b    Budget
	}{
		{name: "invalid currency", b: Budget{Name: "Bad", Max: 100, Currency: "EUR"}},
		{name: "zero max", b: Budget{Name: "Bad", Currency: USD}},
		{name: "negative max", b: Budget{Name: "Bad", Max: -1, Currency: USD}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, err := Render(tt.b); err == nil {
				t.Errorf("Render(%+v) = %q, want error", tt.b, got)
			}
		})
	}
}
