package csvcli

import (
	"strings"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		csv  string
		col  string
		want float64
	}{
		{"price\n10\n20\n", "price", 30},
	}

	for _, tt := range tests {
		got, err := Sum(strings.NewReader(tt.csv), tt.col)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != tt.want {
			t.Errorf("Sum() = %v; want %v", got, tt.want)
		}
	}
}







