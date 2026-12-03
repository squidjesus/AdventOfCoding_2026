package main

import (
	"testing"
)

func TestDay02_1(t *testing.T) {
	tests := []struct {
		input string
		want int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv",35},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got :=part1(tt.input); got != tt.want {
				t.Errorf("Checked: %s; want: %d, got: %d", tt.input, tt.want, got)
			}
		})
	}
}



func TestDay02_2(t *testing.T) {
	tests := []struct {
		input string
		want int
	}{
		{"rrrr", 24},
		{"rybryb", 32},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got :=part2(tt.input); got != tt.want {
				t.Errorf("Checked: %s; want: %d, got: %d", tt.input, tt.want, got)
			}
		})
	}
}
