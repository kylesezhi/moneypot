package budget

import (
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	t.Parallel()

	longest := strings.Repeat("a", maxNameRunes)
	tooLong := strings.Repeat("a", maxNameRunes+1)

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "simple", input: "Groceries", want: "Groceries"},
		{name: "unicode", input: "Café 2026", want: "Café 2026"},
		{name: "internal spaces", input: "House  deposit", want: "House  deposit"},
		{name: "trims surrounding spaces", input: "  Groceries  ", want: "Groceries"},
		{name: "single character", input: "a", want: "a"},
		{name: "max length", input: longest, want: longest},
		{name: "max length unicode", input: strings.Repeat("é", maxNameRunes), want: strings.Repeat("é", maxNameRunes)},

		{name: "empty", input: "", wantErr: true},
		{name: "only whitespace", input: "   ", wantErr: true},
		{name: "dot with spaces", input: " . ", wantErr: true},
		{name: "dot", input: ".", wantErr: true},
		{name: "dot dot", input: "..", wantErr: true},
		{name: "leading dot", input: ".hidden", wantErr: true},
		{name: "forward slash", input: "a/b", wantErr: true},
		{name: "backslash", input: `a\b`, wantErr: true},
		{name: "nul", input: "a\x00b", wantErr: true},
		{name: "newline", input: "a\nb", wantErr: true},
		{name: "tab", input: "a\tb", wantErr: true},
		{name: "delete control", input: "a\x7fb", wantErr: true},
		{name: "too long", input: tooLong, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateName(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ValidateName(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateName(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ValidateName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
