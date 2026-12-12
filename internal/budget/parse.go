package budget

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// utf8BOM is stripped from the beginning of a budget file on read.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// Parse reads and parses a budget file. It strips a leading UTF-8 BOM, accepts
// CRLF or LF line endings, and ignores blank lines and comments. Malformed
// headers and entries are recorded as warnings instead of failing the parse;
// any warning makes the returned budget read-only. Parse never writes.
func Parse(r io.Reader, name string) (Budget, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Budget{}, fmt.Errorf("parse budget %q: %w", name, err)
	}

	data = bytes.TrimPrefix(data, utf8BOM)
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	fields, warnings := parseHeaders(lines)
	if !utf8.Valid(data) {
		warnings = append(warnings, Warning{
			Line:    0,
			Message: "file is not valid UTF-8",
		})
	}
	entries, entryWarnings := parseEntries(lines, fields.currency)
	warnings = append(warnings, entryWarnings...)

	return Budget{
		Name:     name,
		Max:      fields.max,
		Currency: fields.currency,
		Entries:  entries,
		Warnings: warnings,
	}, nil
}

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

// parseEntries parses every entry line in file order. Header lines, blanks, and
// comments are skipped. Each skipped line produces one warning carrying its
// 1-based line number. When currency is invalid, amounts are parsed at their
// own precision instead of the currency exponent, because the budget is
// already read-only.
func parseEntries(lines []string, currency Currency) ([]Entry, []Warning) {
	var entries []Entry
	var warnings []Warning

	for i, line := range lines {
		lineNo := i + 1

		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if _, _, isHeader := splitHeader(trimmed); isHeader {
			continue
		}

		entry, err := parseEntry(trimmed, currency)
		if err != nil {
			warnings = append(warnings, Warning{Line: lineNo, Message: err.Error()})
			continue
		}
		entry.Index = len(entries)
		entries = append(entries, entry)
	}

	return entries, warnings
}

// parseEntry parses one trimmed entry line: date, amount, and an optional note.
func parseEntry(line string, currency Currency) (Entry, error) {
	date, rest := splitField(line)
	amountText, rest := splitField(rest)
	if date == "" || amountText == "" {
		return Entry{}, fmt.Errorf("expected date, amount, and optional note")
	}

	if err := ValidateDate(date); err != nil {
		return Entry{}, fmt.Errorf("invalid date %q", date)
	}

	var amount int64
	var err error
	if currency.Valid() {
		amount, err = ParseMinor(amountText, currency.Exponent())
	} else {
		amount, err = parseAnyDecimal(amountText)
	}
	if err != nil {
		return Entry{}, fmt.Errorf("invalid amount %q: %w", amountText, err)
	}
	if amount == 0 {
		return Entry{}, fmt.Errorf("amount must not be zero")
	}

	note, err := ValidateNote(rest)
	if err != nil {
		return Entry{}, fmt.Errorf("invalid note: %w", err)
	}

	return Entry{Date: date, Amount: amount, Note: note}, nil
}

// splitField removes leading whitespace and returns the next whitespace-
// delimited field plus the unconsumed remainder.
func splitField(s string) (field, rest string) {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	if i := strings.IndexFunc(s, unicode.IsSpace); i >= 0 {
		return s[:i], s[i:]
	}
	return s, ""
}
