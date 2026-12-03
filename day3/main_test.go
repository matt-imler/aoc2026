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
		got := countSquares(parseGrid(tt.input))
		if got != tt.want {
			t.Errorf("got %d, want %d", got, tt.want)
		}
	}
}

func TestPart2(t *testing.T) {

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
