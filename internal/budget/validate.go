package budget

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// maxNameRunes is the maximum length of a budget name in characters.
const maxNameRunes = 100

// maxNoteRunes is the maximum length of an entry note in characters.
const maxNoteRunes = 500

// ValidateName trims a budget name and checks that it is safe to use as an
// immediate child filename. It returns the trimmed canonical name. Unsupported
// names include empty values, names longer than 100 characters, path
// separators, NUL/control characters, "." and "..", and names starting with a
// dot.
func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("name must not be empty")
	}
	if utf8.RuneCountInString(trimmed) > maxNameRunes {
		return "", fmt.Errorf("name must be at most %d characters", maxNameRunes)
	}
	if trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("name %q is not allowed", trimmed)
	}
	if strings.HasPrefix(trimmed, ".") {
		return "", fmt.Errorf("name must not start with a dot")
	}

	for _, r := range trimmed {
		switch {
		case r == '/' || r == '\\':
			return "", fmt.Errorf("name must not contain path separators")
		case r == 0 || unicode.IsControl(r):
			return "", fmt.Errorf("name must not contain control characters")
		}
	}

	return trimmed, nil
}

// ValidateDate reports whether date is an exact YYYY-MM-DD calendar date.
// Impossible dates such as 2026-02-30 and 2025-02-29 are rejected.
func ValidateDate(date string) error {
	if len(date) != len("2006-01-02") {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date %q", date)
	}
	// Reject non-canonical spellings even if time.Parse accepted them.
	if parsed.Format("2006-01-02") != date {
		return fmt.Errorf("invalid date %q", date)
	}
	return nil
}

// ValidateNote trims a note and enforces the 500-character limit. Control
// characters are rejected. It returns the trimmed canonical note.
func ValidateNote(note string) (string, error) {
	trimmed := strings.TrimSpace(note)
	if utf8.RuneCountInString(trimmed) > maxNoteRunes {
		return "", fmt.Errorf("note must be at most %d characters", maxNoteRunes)
	}
	for _, r := range trimmed {
		if r == 0 || unicode.IsControl(r) {
			return "", fmt.Errorf("note must not contain control characters")
		}
	}
	return trimmed, nil
}
