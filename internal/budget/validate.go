package budget

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxNameRunes is the maximum length of a budget name in characters.
const maxNameRunes = 100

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
