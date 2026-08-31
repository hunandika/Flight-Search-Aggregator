package util

import (
	"slices"
	"strconv"
	"strings"
)

// FormatIDR formats whole rupiah with dot thousands separators (e.g. 1250000 → "1.250.000").
func FormatIDR(amount int64) string {
	if amount < 0 {
		return strconv.FormatInt(amount, 10)
	}
	digits := strconv.FormatInt(amount, 10)
	if len(digits) <= 3 {
		return digits
	}
	var groups []string
	for len(digits) > 3 {
		groups = append(groups, digits[len(digits)-3:])
		digits = digits[:len(digits)-3]
	}
	groups = append(groups, digits)
	slices.Reverse(groups)
	return strings.Join(groups, ".")
}
