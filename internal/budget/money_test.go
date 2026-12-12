package budget

import "testing"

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
