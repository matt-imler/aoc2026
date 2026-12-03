package main

import "testing"

const example = "obbvb"

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		got := part1(tt.input)
		if got != tt.want {
			t.Errorf("part1(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"vrvbvg", 33},
		{"rybryb", 32},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		got := part2(tt.input)
		if got != tt.want {
			t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}
