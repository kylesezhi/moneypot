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

func TestValidateDate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "regular", input: "2026-12-09"},
		{name: "leap day", input: "2024-02-29"},
		{name: "century leap day", input: "2000-02-29"},
		{name: "last day of month", input: "2026-01-31"},
		{name: "first day", input: "2026-01-01"},

		{name: "empty", input: "", wantErr: true},
		{name: "non-leap leap day", input: "2025-02-29", wantErr: true},
		{name: "non-leap century", input: "1900-02-29", wantErr: true},
		{name: "impossible day", input: "2026-02-30", wantErr: true},
		{name: "day zero", input: "2026-01-00", wantErr: true},
		{name: "day too large", input: "2026-01-32", wantErr: true},
		{name: "month zero", input: "2026-00-10", wantErr: true},
		{name: "month too large", input: "2026-13-10", wantErr: true},
		{name: "one-digit month", input: "2026-1-01", wantErr: true},
		{name: "one-digit day", input: "2026-01-1", wantErr: true},
		{name: "two-digit year", input: "26-01-01", wantErr: true},
		{name: "slashes", input: "2026/01/01", wantErr: true},
		{name: "trailing space", input: "2026-01-01 ", wantErr: true},
		{name: "leading space", input: " 2026-01-01", wantErr: true},
		{name: "letters", input: "2026-0a-01", wantErr: true},
		{name: "timestamp", input: "2026-01-01T00:00:00Z", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateDate(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ValidateDate(%q) = nil, want error", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("ValidateDate(%q) returned error: %v", tt.input, err)
			}
		})
	}
}

func TestValidateNote(t *testing.T) {
	t.Parallel()

	maxNote := strings.Repeat("a", maxNoteRunes)

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "simple", input: "Linen rentals", want: "Linen rentals"},
		{name: "empty", input: "", want: ""},
		{name: "whitespace only", input: "   ", want: ""},
		{name: "trims", input: "  Bakery cake  ", want: "Bakery cake"},
		{name: "internal spaces", input: "Live jazz trio", want: "Live jazz trio"},
		{name: "unicode", input: "Café au lait", want: "Café au lait"},
		{name: "max length", input: maxNote, want: maxNote},
		{name: "max length unicode", input: strings.Repeat("é", maxNoteRunes), want: strings.Repeat("é", maxNoteRunes)},

		{name: "too long", input: maxNote + "a", wantErr: true},
		{name: "interior newline", input: "a\nb", wantErr: true},
		{name: "interior tab", input: "a\tb", wantErr: true},
		{name: "nul", input: "a\x00b", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateNote(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ValidateNote(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateNote(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ValidateNote(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
