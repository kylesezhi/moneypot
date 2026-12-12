package budget

// Currency is a supported currency code.
type Currency string

const (
	// USD stores money in cents (exponent 2).
	USD Currency = "USD"
	// CLP stores money in whole pesos (exponent 0).
	CLP Currency = "CLP"
)

// Valid reports whether c is a supported currency.
func (c Currency) Valid() bool {
	switch c {
	case USD, CLP:
		return true
	default:
		return false
	}
}

// Exponent returns the number of decimal places c uses for minor units.
// Callers must check Valid first; an unsupported currency returns 0.
func (c Currency) Exponent() int {
	switch c {
	case USD:
		return 2
	case CLP:
		return 0
	default:
		return 0
	}
}
