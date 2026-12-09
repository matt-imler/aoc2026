package main

import (
	"os"
	"strings"
	"testing"
)

// Put EVERY example from the puzzle in these tables.
// Run one case: go test -run 'TestPart1/example_1' -v
/*
func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example 1", `rgbrgbrgbr`, 3},
		{"example 2", `?rv`, 2},
		{"example 3", `o??v???y`, 5},
		{"example 4", `??bg?v??`, 4},
		{"example 5", `??b?????`, 1},
		{"example 6", `???`, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(strings.TrimSpace(tt.input))
			if got != tt.want {
				t.Errorf("part1() = %d, want %d\ninput:\n%s", got, tt.want, tt.input)
			}
		})
	}
}
*/

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example 1", "rgbrgbrgbr", 3},
		{"example 2", "?rv", 2},
		{"example 3", "o??v???y", 5},
		{"example 4", "??bg?v??", 4},
		{"example 5", "??b?????", 1},
		{"example 6", "???", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minInstructions(tt.input); got != tt.want {
				t.Errorf("minInstructions(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	input := `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`
	if got := part1(strings.TrimSpace(input)); got != 16 {
		t.Errorf("part1() = %d, want 16", got)
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			"example 1",
			`
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`,
			16,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(strings.TrimSpace(tt.input))
			if got != tt.want {
				t.Errorf("part2() = %d, want %d\ninput:\n%s", got, tt.want, tt.input)
			}
		})
	}
}

func TestJoin(t *testing.T) {
	input := `
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`
	want := "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"
	if got := strings.Join(parse1(input), ""); got != want {
		t.Errorf("joined =\n%s\nwant\n%s", got, want)
	}
}

// go test -bench . -benchmem
// To compare versions, add sub-benchmarks with b.Run("V1", ...).
func BenchmarkParts(b *testing.B) {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		b.Skip("no input.txt")
	}
	input := strings.TrimSpace(string(data))

	b.Run("part1", func(b *testing.B) {
		for b.Loop() {
			part1(input)
		}
	})
	b.Run("part2", func(b *testing.B) {
		for b.Loop() {
			part2(input)
		}
	})
}
