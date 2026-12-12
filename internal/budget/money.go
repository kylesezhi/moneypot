package budget

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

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

// ParseMinor converts an exact decimal string into int64 minor units for the
// given exponent. The accepted form is an optional sign, one or more digits,
// and an optional fraction introduced by a dot. Scientific notation, the empty
// string, more than exponent fractional digits, and values outside the int64
// range are rejected. Fewer fractional digits than the exponent are accepted
// and scaled (for example "1.5" with exponent 2 is 150).
func ParseMinor(s string, exponent int) (int64, error) {
	if exponent < 0 {
		return 0, fmt.Errorf("parse minor units: negative precision %d", exponent)
	}
	if s == "" {
		return 0, fmt.Errorf("parse minor units: empty value")
	}

	negative := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		negative = true
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("parse minor units: missing digits")
	}

	whole, fraction, hasFraction := strings.Cut(s, ".")
	if !isDigits(whole) {
		return 0, fmt.Errorf("parse minor units: invalid whole part %q", whole)
	}
	if hasFraction && !isDigits(fraction) {
		return 0, fmt.Errorf("parse minor units: invalid fractional part %q", fraction)
	}
	if len(fraction) > exponent {
		return 0, fmt.Errorf("parse minor units: %q has more than %d decimal places", s, exponent)
	}

	whole = strings.TrimLeft(whole, "0")
	if whole == "" && strings.Trim(fraction, "0") == "" {
		return 0, nil
	}
	if whole == "" {
		whole = "0"
	}

	// uint64 holds at most 20 decimal digits, so anything longer overflows int64.
	if len(whole)+exponent > 20 {
		return 0, fmt.Errorf("parse minor units: %q overflows int64", s)
	}

	digits := whole + fraction + strings.Repeat("0", exponent-len(fraction))
	magnitude, err := strconv.ParseUint(digits, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse minor units: %q overflows int64", s)
	}

	if negative {
		if magnitude > 1<<63 {
			return 0, fmt.Errorf("parse minor units: %q overflows int64", s)
		}
		if magnitude == 1<<63 {
			return math.MinInt64, nil
		}
		return -int64(magnitude), nil
	}
	if magnitude > math.MaxInt64 {
		return 0, fmt.Errorf("parse minor units: %q overflows int64", s)
	}
	return int64(magnitude), nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// FormatMinor renders int64 minor units as a canonical decimal string with
// exactly exponent fractional digits. Negative values get a single leading
// minus sign; positive values never get a plus sign. It is safe for
// math.MinInt64. A non-positive exponent renders whole units.
func FormatMinor(minor int64, exponent int) string {
	negative := minor < 0

	var magnitude uint64
	if negative {
		// Negate without overflowing on math.MinInt64.
		magnitude = uint64(-(minor + 1)) + 1
	} else {
		magnitude = uint64(minor)
	}

	digits := strconv.FormatUint(magnitude, 10)
	if exponent > 0 {
		if len(digits) <= exponent {
			digits = strings.Repeat("0", exponent-len(digits)+1) + digits
		}
		split := len(digits) - exponent
		digits = digits[:split] + "." + digits[split:]
	}
	if negative {
		return "-" + digits
	}
	return digits
}
