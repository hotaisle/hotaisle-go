package api_test

import (
	"math"
	"testing"

	"github.com/hotaisle/hotaisle-go/api"
)

func TestParseUSDCents(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		value string
		want  int64
	}{
		{value: "0", want: 0},
		{value: "25", want: 2500},
		{value: "25.0", want: 2500},
		{value: "25.01", want: 2501},
		{value: " 25.01 ", want: 2501},
		{value: "92233720368547758.07", want: math.MaxInt64},
	} {
		t.Run(test.value, func(t *testing.T) {
			t.Parallel()
			got, err := api.ParseUSDCents(test.value)
			if err != nil {
				t.Fatalf("ParseUSDCents(%q) error = %v", test.value, err)
			}
			if got != test.want {
				t.Fatalf("ParseUSDCents(%q) = %d, want %d", test.value, got, test.want)
			}
		})
	}
}

func TestParseUSDCentsRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"", ".", ".25", "25.", "-1", "+1", "$25", "1.001", "1e2", "NaN", "Inf",
		"1 2", "1\n2", "92233720368547758.08", "92233720368547759",
	} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			if _, err := api.ParseUSDCents(value); err == nil {
				t.Fatalf("ParseUSDCents(%q) returned nil error", value)
			}
		})
	}
}

func TestFormatUSDCents(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		cents int64
		want  string
	}{
		"zero":      {cents: 0, want: "$0.00"},
		"cents":     {cents: 7, want: "$0.07"},
		"dollars":   {cents: 12345, want: "$123.45"},
		"negative":  {cents: -12345, want: "-$123.45"},
		"max int64": {cents: math.MaxInt64, want: "$92233720368547758.07"},
		"min int64": {cents: math.MinInt64, want: "-$92233720368547758.08"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := api.FormatUSDCents(test.cents)
			if got != test.want {
				t.Fatalf("FormatUSDCents(%d) = %q, want %q", test.cents, got, test.want)
			}
		})
	}
}
