package main

import (
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#...#
          .....
          .....
          .....
          #...#`, 1},
		{`.#..#
          .....
          .....
          .#..#
          .....`, 1},
		{`.....
          .....
          .##..
          .##..
          .....`, 1},
		{`#.###
          .##.#
          ##.##
          .#.#.
          .##.#`, 1},
		{`#..#
          .##.
          .##.
          #..#`, 2},
		{`#...#
          .....
          ..#.#
          .....
          #.#.#`, 2},
		{`#...#..
          .......
          ..#...#
          .......
          #...#..
          .......
          ..#...#`, 2},
		{`.##..
          .##.#
          .....
          #.##.
          ..##.`, 2},
		{`#.#.#
          .....
          #.#.#
          .....
          #.#.#`, 5},
		{`#####
          #####
          #####
          #####
          #####`, 30},
	}

	for _, tt := range tests {
		got := countSquaresV2(parseGrid(tt.input))
		if got != tt.want {
			t.Errorf("got %d, want %d", got, tt.want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{`#...#
          .....
          .....
          .....
          #...#`, 1},
		{`.#...
          ....#
          .....
          #....
          ...#.`, 1},
		{`....#..
          .......
          #......
          .......
          ......#
          .......
          ..#....`, 1},
		{`..#..
          .....
          #...#
          .....
          ..#..`, 1},
		{`#..#..#
          .......
          .......
          #..#..#
          .......
          .......
          #..#..#`, 6},
		{`..#....
          ....#..
          .#....#
          ...#...
          #....#.
          ..#....
          ....#..`, 6},
		{`#.###
          .##.#
          ##.##
          .#.#.
          .##.#`, 5},
		{`#######
          #######
          #######
          #######
          #######
          #######
          #######`, 196},
	}

	for _, tt := range tests {
		tGrid := parseGrid(tt.input)
		got := countRotatedSquares(tGrid)
		if got != tt.want {
			t.Errorf("got %d, want %d", got, tt.want)
		}
	}
}

func BenchmarkCount(b *testing.B) {
	grid, err := readGrid("input.txt")
	if err != nil {
		b.Fatal(err)
	}

	b.Run("V1", func(b *testing.B) {
		for b.Loop() {
			countSquares(grid)
		}
	})
	b.Run("V2", func(b *testing.B) {
		for b.Loop() {
			countSquaresV2(grid)
		}
	})
}
