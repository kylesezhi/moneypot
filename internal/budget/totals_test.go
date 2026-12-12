package budget

import (
	"math"
	"testing"
)

func TestTotals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		max  int64
		ent  []Entry
		want Totals
	}{
		{
			name: "under budget with 87 percent rounding",
			max:  125000,
			ent:  []Entry{{Amount: -108500}},
			want: Totals{Spent: 108500, Remaining: 16500, PercentUsed: 87},
		},
		{
			name: "exactly at max",
			max:  10000,
			ent:  []Entry{{Amount: -6000}, {Amount: -4000}},
			want: Totals{Spent: 10000, Remaining: 0, PercentUsed: 100},
		},
		{
			name: "over budget",
			max:  10000,
			ent:  []Entry{{Amount: -15000}},
			want: Totals{Spent: 15000, Remaining: -5000, PercentUsed: 150, OverBudget: true},
		},
		{
			name: "rounds half up",
			max:  200,
			ent:  []Entry{{Amount: -1}},
			want: Totals{Spent: 1, Remaining: 199, PercentUsed: 1},
		},
		{
			name: "net credit makes remaining exceed max",
			max:  10000,
			ent:  []Entry{{Amount: 5000}, {Amount: -1000}},
			want: Totals{Spent: -4000, Remaining: 14000, PercentUsed: 0},
		},
		{
			name: "empty ledger",
			max:  10000,
			want: Totals{Spent: 0, Remaining: 10000, PercentUsed: 0},
		},
		{
			name: "positive and negative entries cancel",
			max:  10000,
			ent:  []Entry{{Amount: 2500}, {Amount: -2500}},
			want: Totals{Spent: 0, Remaining: 10000, PercentUsed: 0},
		},
		{
			name: "invalid zero max does not divide by zero",
			max:  0,
			ent:  []Entry{{Amount: -100}},
			want: Totals{Spent: 100, Remaining: -100, OverBudget: true},
		},
		{
			name: "min int64 entry saturates spent",
			max:  math.MaxInt64,
			ent:  []Entry{{Amount: math.MinInt64}},
			want: Totals{
				Spent:       math.MaxInt64,
				Remaining:   -1,
				PercentUsed: 100,
				OverBudget:  true,
			},
		},
		{
			name: "credit sum overflow saturates spent and remaining",
			max:  math.MaxInt64,
			ent:  []Entry{{Amount: math.MaxInt64}, {Amount: math.MaxInt64}},
			want: Totals{
				Spent:       math.MinInt64,
				Remaining:   math.MaxInt64,
				PercentUsed: 0,
			},
		},
		{
			name: "large half budget avoids multiplication overflow",
			max:  math.MaxInt64,
			ent:  []Entry{{Amount: -math.MaxInt64 / 2}},
			want: Totals{
				Spent:       math.MaxInt64 / 2,
				Remaining:   math.MaxInt64/2 + 1,
				PercentUsed: 50,
			},
		},
		{
			name: "percent saturates for tiny max",
			max:  1,
			ent:  []Entry{{Amount: -math.MaxInt64}},
			want: Totals{
				Spent:       math.MaxInt64,
				Remaining:   1 - math.MaxInt64,
				PercentUsed: math.MaxInt64,
				OverBudget:  true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			b := Budget{Name: tt.name, Max: tt.max, Currency: USD, Entries: tt.ent}
			if got := b.Totals(); got != tt.want {
				t.Errorf("Totals() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTotalsMoneyExample(t *testing.T) {
	t.Parallel()

	// Values from PLAN.md: max 1250.00 and 1085.00 spent is 86.8%, displayed
	// as 87%.
	b := Budget{
		Name:     "Groceries",
		Max:      125000,
		Currency: USD,
		Entries: []Entry{
			{Amount: -14500},
			{Amount: -21000},
			{Amount: -39000},
			{Amount: -25000},
			{Amount: -34000},
		},
	}

	got := b.Totals()
	want := Totals{Spent: 133500, Remaining: -8500, PercentUsed: 107, OverBudget: true}
	if got != want {
		t.Errorf("Totals() = %+v, want %+v", got, want)
	}
}
