package budget

import (
	"fmt"
	"strings"
)

// headerFields holds the validated required header values.
type headerFields struct {
	max      int64
	currency Currency
}

// headerValue is a raw header entry together with the line it appeared on.
type headerValue struct {
	line  int
	value string
}

// parseHeaders extracts max and currency from the key/value header lines.
// Blank lines and comments are ignored here; non-header lines are left for the
// entry parser. Every problem is returned as a warning, which makes the budget
// read-only. Line 0 is used for values that are missing entirely.
func parseHeaders(lines []string) (headerFields, []Warning) {
	var fields headerFields
	var warnings []Warning

	values := make(map[string]headerValue)
	for i, line := range lines {
		key, value, ok := splitHeader(line)
		if !ok {
			continue
		}

		if first, duplicate := values[key]; duplicate {
			warnings = append(warnings, Warning{
				Line:    i + 1,
				Message: fmt.Sprintf("duplicate %q header (first defined on line %d)", key, first.line),
			})
			continue
		}
		values[key] = headerValue{line: i + 1, value: value}

		switch key {
		case "max", "currency":
		default:
			warnings = append(warnings, Warning{
				Line:    i + 1,
				Message: fmt.Sprintf("unknown header %q", key),
			})
		}
	}

	if currencyHeader, ok := values["currency"]; !ok {
		warnings = append(warnings, Warning{
			Line:    0,
			Message: `missing required "currency" header`,
		})
	} else if currency := Currency(currencyHeader.value); currency.Valid() {
		fields.currency = currency
	} else {
		warnings = append(warnings, Warning{
			Line:    currencyHeader.line,
			Message: fmt.Sprintf("invalid currency %q (expected USD or CLP)", currencyHeader.value),
		})
	}

	maxHeader, ok := values["max"]
	if !ok {
		warnings = append(warnings, Warning{
			Line:    0,
			Message: `missing required "max" header`,
		})
		return fields, warnings
	}

	// Check syntax and sign independently of the currency so a bad max is
	// reported even when the currency header is also invalid.
	value, err := parseAnyDecimal(maxHeader.value)
	switch {
	case err != nil:
		warnings = append(warnings, Warning{
			Line:    maxHeader.line,
			Message: fmt.Sprintf("invalid max %q", maxHeader.value),
		})
		return fields, warnings
	case value <= 0:
		warnings = append(warnings, Warning{
			Line:    maxHeader.line,
			Message: "max must be greater than zero",
		})
		return fields, warnings
	}

	// Without a valid currency the exponent is unknown, so the value is left
	// at zero; the budget is already read-only.
	if !fields.currency.Valid() {
		return fields, warnings
	}

	value, err = ParseMinor(maxHeader.value, fields.currency.Exponent())
	if err != nil {
		warnings = append(warnings, Warning{
			Line:    maxHeader.line,
			Message: fmt.Sprintf("max %q is not valid for %s", maxHeader.value, fields.currency),
		})
		return fields, warnings
	}
	fields.max = value
	return fields, warnings
}

// splitHeader recognizes a "key: value" line. Keys must start with a lowercase
// letter and contain only lowercase letters, digits, underscores, or hyphens.
func splitHeader(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}

	colon := strings.IndexByte(line, ':')
	if colon < 0 {
		return "", "", false
	}

	key = strings.TrimSpace(line[:colon])
	if key == "" || key[0] < 'a' || key[0] > 'z' {
		return "", "", false
	}
	for i := 1; i < len(key); i++ {
		c := key[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return "", "", false
	}

	return key, strings.TrimSpace(line[colon+1:]), true
}

// parseAnyDecimal parses a decimal string at whatever precision it happens to
// use. It is used only to check max syntax when the currency exponent is not
// yet known.
func parseAnyDecimal(s string) (int64, error) {
	exponent := 0
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		exponent = len(s) - dot - 1
	}
	return ParseMinor(s, exponent)
}
