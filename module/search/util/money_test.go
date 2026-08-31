package util

import "testing"

func TestFormatIDR(t *testing.T) {
	tests := []struct {
		amount int64
		want   string
	}{
		{1_250_000, "1.250.000"},
		{595_000, "595.000"},
		{500, "500"},
	}
	for _, tt := range tests {
		if got := FormatIDR(tt.amount); got != tt.want {
			t.Fatalf("FormatIDR(%d) = %q, want %q", tt.amount, got, tt.want)
		}
	}
}
