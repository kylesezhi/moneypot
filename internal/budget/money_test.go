package budget

import (
	"math"
	"testing"
)

func TestCurrencyValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		currency Currency
		want     bool
	}{
		{name: "USD", currency: USD, want: true},
		{name: "CLP", currency: CLP, want: true},
		{name: "empty", currency: "", want: false},
		{name: "unsupported", currency: "EUR", want: false},
		{name: "lowercase", currency: "usd", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.currency.Valid(); got != tt.want {
				t.Errorf("Currency(%q).Valid() = %v, want %v", tt.currency, got, tt.want)
			}
		})
	}
}

func TestCurrencyExponent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		currency Currency
		want     int
	}{
		{name: "USD", currency: USD, want: 2},
		{name: "CLP", currency: CLP, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.currency.Exponent(); got != tt.want {
				t.Errorf("Currency(%q).Exponent() = %d, want %d", tt.currency, got, tt.want)
			}
		})
	}
}

func TestParseMinor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		exponent int
		want     int64
		wantErr  bool
	}{
		// Valid input, USD (exponent 2).
		{name: "whole USD", input: "1250", exponent: 2, want: 125000},
		{name: "one decimal USD", input: "1250.5", exponent: 2, want: 125050},
		{name: "two decimals USD", input: "1250.50", exponent: 2, want: 125050},
		{name: "negative USD", input: "-145.00", exponent: 2, want: -14500},
		{name: "explicit plus", input: "+4", exponent: 2, want: 400},
		{name: "zero", input: "0", exponent: 2, want: 0},
		{name: "negative zero", input: "-0.00", exponent: 2, want: 0},
		{name: "leading zero fraction", input: "0.05", exponent: 2, want: 5},
		{name: "leading zeros", input: "0001250.5", exponent: 2, want: 125050},
		{name: "max int64 USD", input: "92233720368547758.07", exponent: 2, want: math.MaxInt64},
		{name: "min int64 USD", input: "-92233720368547758.08", exponent: 2, want: math.MinInt64},

		// Valid input, CLP (exponent 0).
		{name: "whole CLP", input: "600000", exponent: 0, want: 600000},
		{name: "plus CLP", input: "+4", exponent: 0, want: 4},
		{name: "max int64 CLP", input: "9223372036854775807", exponent: 0, want: math.MaxInt64},
		{name: "min int64 CLP", input: "-9223372036854775808", exponent: 0, want: math.MinInt64},

		// Invalid input.
		{name: "empty", input: "", exponent: 2, wantErr: true},
		{name: "sign only plus", input: "+", exponent: 2, wantErr: true},
		{name: "sign only minus", input: "-", exponent: 2, wantErr: true},
		{name: "dot only", input: ".", exponent: 2, wantErr: true},
		{name: "missing whole digits", input: ".5", exponent: 2, wantErr: true},
		{name: "missing fraction digits", input: "1.", exponent: 2, wantErr: true},
		{name: "extra decimals USD", input: "1.234", exponent: 2, wantErr: true},
		{name: "extra decimals CLP", input: "1.5", exponent: 0, wantErr: true},
		{name: "two dots", input: "1.2.3", exponent: 2, wantErr: true},
		{name: "double sign", input: "--1", exponent: 2, wantErr: true},
		{name: "scientific notation", input: "1e3", exponent: 2, wantErr: true},
		{name: "upper scientific notation", input: "1E3", exponent: 2, wantErr: true},
		{name: "leading space", input: " 1", exponent: 2, wantErr: true},
		{name: "trailing space", input: "1 ", exponent: 2, wantErr: true},
		{name: "comma decimal", input: "1,5", exponent: 2, wantErr: true},
		{name: "non-ASCII digits", input: "١٢٣", exponent: 2, wantErr: true},
		{name: "positive overflow", input: "92233720368547758.08", exponent: 2, wantErr: true},
		{name: "negative overflow", input: "-92233720368547758.09", exponent: 2, wantErr: true},
		{name: "positive overflow CLP", input: "9223372036854775808", exponent: 0, wantErr: true},
		{name: "negative overflow CLP", input: "-9223372036854775809", exponent: 0, wantErr: true},
		{name: "many digits", input: "123456789012345678901234567890", exponent: 2, wantErr: true},
		{name: "negative precision", input: "1", exponent: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseMinor(tt.input, tt.exponent)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseMinor(%q, %d) = %d, want error", tt.input, tt.exponent, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseMinor(%q, %d) returned error: %v", tt.input, tt.exponent, err)
			}
			if got != tt.want {
				t.Errorf("ParseMinor(%q, %d) = %d, want %d", tt.input, tt.exponent, got, tt.want)
			}
		})
	}
}

func TestFormatMinor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		minor    int64
		exponent int
		want     string
	}{
		{name: "USD whole thousands", minor: 125000, exponent: 2, want: "1250.00"},
		{name: "USD cents", minor: 125050, exponent: 2, want: "1250.50"},
		{name: "USD leading zero", minor: 5, exponent: 2, want: "0.05"},
		{name: "USD zero", minor: 0, exponent: 2, want: "0.00"},
		{name: "USD negative", minor: -8500, exponent: 2, want: "-85.00"},
		{name: "USD negative cents only", minor: -5, exponent: 2, want: "-0.05"},
		{name: "CLP whole", minor: 600000, exponent: 0, want: "600000"},
		{name: "CLP zero", minor: 0, exponent: 0, want: "0"},
		{name: "CLP negative", minor: -11200, exponent: 0, want: "-11200"},
		{name: "max int64 USD", minor: math.MaxInt64, exponent: 2, want: "92233720368547758.07"},
		{name: "min int64 USD", minor: math.MinInt64, exponent: 2, want: "-92233720368547758.08"},
		{name: "max int64 CLP", minor: math.MaxInt64, exponent: 0, want: "9223372036854775807"},
		{name: "min int64 CLP", minor: math.MinInt64, exponent: 0, want: "-9223372036854775808"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := FormatMinor(tt.minor, tt.exponent); got != tt.want {
				t.Errorf("FormatMinor(%d, %d) = %q, want %q", tt.minor, tt.exponent, got, tt.want)
			}
		})
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		minor    int64
		exponent int
	}{
		{name: "USD zero", minor: 0, exponent: 2},
		{name: "USD positive", minor: 125050, exponent: 2},
		{name: "USD negative", minor: -8500, exponent: 2},
		{name: "CLP positive", minor: 600000, exponent: 0},
		{name: "CLP negative", minor: -11200, exponent: 0},
		{name: "max int64", minor: math.MaxInt64, exponent: 2},
		{name: "min int64", minor: math.MinInt64, exponent: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			text := FormatMinor(tt.minor, tt.exponent)
			got, err := ParseMinor(text, tt.exponent)
			if err != nil {
				t.Fatalf("ParseMinor(%q, %d) returned error: %v", text, tt.exponent, err)
			}
			if got != tt.minor {
				t.Errorf("round trip of %d gave %d through %q", tt.minor, got, text)
			}
		})
	}
}
