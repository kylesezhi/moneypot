package budget

import (
	"math"
	"math/big"
)

// Totals computes the derived money figures for the budget. Expenses are
// negative entries and credits are positive ones, so spent is the negated sum
// of all amounts and may itself be negative when credits outweigh expenses.
//
// All intermediate arithmetic uses arbitrary-precision integers. Values that do
// not fit in int64 saturate at math.MinInt64 or math.MaxInt64 rather than
// wrapping. PercentUsed is rounded half up and clamped to math.MaxInt64.
func (b Budget) Totals() Totals {
	sum := new(big.Int)
	for _, entry := range b.Entries {
		sum.Add(sum, big.NewInt(entry.Amount))
	}

	// spent = -sum(amounts). Negating math.MinInt64 cannot be represented as an
	// int64, so keep the exact value for comparing and computing the remainder.
	spent := new(big.Int).Neg(sum)
	limit := big.NewInt(b.Max)

	return Totals{
		Spent:       clampInt64(spent),
		Remaining:   clampInt64(new(big.Int).Sub(limit, spent)),
		PercentUsed: percentUsed(spent, limit),
		OverBudget:  spent.Cmp(limit) > 0,
	}
}

// clampInt64 converts v to an int64, saturating at the int64 bounds.
func clampInt64(v *big.Int) int64 {
	switch {
	case v.IsInt64():
		return v.Int64()
	case v.Sign() < 0:
		return math.MinInt64
	default:
		return math.MaxInt64
	}
}

// percentUsed returns max(0, round(spent/max*100)). It works on exact values so
// the multiplication cannot overflow and non-positive spending reports 0.
func percentUsed(spent, limit *big.Int) int64 {
	if limit.Sign() <= 0 || spent.Sign() <= 0 {
		return 0
	}

	numerator := new(big.Int).Mul(spent, big.NewInt(100))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, limit, remainder)

	// Round half up: an exact .5 rounds away from zero, which is up here.
	if new(big.Int).Lsh(remainder, 1).Cmp(limit) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	if !quotient.IsInt64() {
		return math.MaxInt64
	}
	return quotient.Int64()
}
