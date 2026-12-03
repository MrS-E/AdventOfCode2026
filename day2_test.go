//go:build day2

package main

import "testing"

func TestTotalDistance(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		program string
		want    int
	}{
		{name: "example 1", pattern: "roygbv", program: "obbvb", want: 16},
		{name: "example 2", pattern: "roygbv", program: "roygbv", want: 11},
		{name: "example 3", pattern: "roygbv", program: "vbgyor", want: 30},
		{name: "example 4", pattern: "roygbv", program: "vvvvvv", want: 35},
		{name: "custom pattern", pattern: "abc", program: "bca", want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := totalDistance(tt.pattern, tt.program)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("totalDistance(%q, %q) = %d, want %d", tt.pattern, tt.program, got, tt.want)
			}
		})
	}
}

func TestMaxRearrangedDistance(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		program string
		want    int
	}{
		{name: "example 1", pattern: "roygbv", program: "rybryb", want: 32},
		{name: "example 2", pattern: "roygbv", program: "vrvbvg", want: 33},
		{name: "example 3", pattern: "roygbv", program: "groovyyoyo", want: 55},
		{name: "example 4", pattern: "roygbv", program: "roygbvroygbvroygbv", want: 103},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := maxRearrangedDistance(tt.pattern, tt.program)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("maxRearrangedDistance(%q, %q) = %d, want %d", tt.pattern, tt.program, got, tt.want)
			}
		})
	}
}
