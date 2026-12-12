package budget

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseInvalidUTF8(t *testing.T) {
	t.Parallel()

	content := append([]byte("max: 10.00\ncurrency: USD\n\n2026-12-09  -1.00  "), 0xff, '\n')
	parsed, err := Parse(bytes.NewReader(content), "Bad")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if !parsed.ReadOnly() {
		t.Fatal("invalid UTF-8 budget was not marked read-only")
	}

	found := false
	for _, warning := range parsed.Warnings {
		if strings.Contains(warning.Message, "UTF-8") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("warnings = %+v, want a UTF-8 warning", parsed.Warnings)
	}
}
