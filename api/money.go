package api

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FormatUSDCents formats a signed US cent amount as a dollar string (e.g., 12345 -> "$123.45").
func FormatUSDCents(cents int64) string {
	if cents < 0 {
		return fmt.Sprintf("-$%d.%02d", -(cents / 100), -(cents % 100))
	}
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

// ParseUSDCents parses a non-negative USD amount with at most two fractional digits.
func ParseUSDCents(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("amount is empty")
	}
	whole, fractional, found := strings.Cut(value, ".")
	if whole == "" || !decimalDigits(whole) || (found && (fractional == "" || len(fractional) > 2 ||
		!decimalDigits(fractional))) {
		return 0, errors.New("amount must be a non-negative USD value with at most two decimal places")
	}
	dollars, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || dollars > math.MaxInt64/100 {
		return 0, errors.New("amount is too large")
	}
	cents := dollars * 100
	if found {
		fractionalCents, err := strconv.ParseInt(fractional, 10, 64)
		if err != nil {
			return 0, errors.New("amount has an invalid fractional part")
		}
		if len(fractional) == 1 {
			fractionalCents *= 10
		}
		if cents > math.MaxInt64-fractionalCents {
			return 0, errors.New("amount is too large")
		}
		cents += fractionalCents
	}
	return cents, nil
}

func decimalDigits(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
