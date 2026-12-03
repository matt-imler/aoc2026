package main

import (
	//"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func readGrid(path string) ([][]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseGrid(string(data)), nil
}

func parseGrid(input string) [][]bool {
	var grid [][]bool
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		row := make([]bool, len(line))
		for c := 0; c < len(line); c++ {
			row[c] = line[c] == '#'
		}
		grid = append(grid, row)
	}
	return grid
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	grid, err := readGrid(path)
	if err != nil {
		log.Fatal(err)
	}

	rows, cols := len(grid), len(grid[0])
	fmt.Println("grid size: ", rows, "x", cols)

	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid))

}

func part1(grid [][]bool) int {
	return countSquaresV2(grid)
}

func part2(grid [][]bool) int {
	return 0
}

func countSquares(grid [][]bool) int {
	total := 0

	for i := range grid {
		dSlice := []int{}

		if i == len(grid)-1 {
			continue
		}
		for j := range grid[i] {
			if grid[i][j] {
				for k := j + 1; k < len(grid[i]); k++ {
					if grid[i][k] {
						dSlice = append(dSlice, k-j)
					}
				}
				for _, d := range dSlice {
					if i+d >= len(grid) {
						break
					}
					if grid[i+d][j] && grid[i+d][j+d] {
						total++
					}
				}
			}
			dSlice = nil
		}
	}

	return total
}

func countSquaresV2(grid [][]bool) int {
	total := 0
	var cols []int

	for i := range grid {
		if i == len(grid)-1 {
			continue
		}

		cols = cols[:0]
		for j, tree := range grid[i] {
			if tree {
				cols = append(cols, j)
			}
		}
		for a := 0; a < len(cols); a++ {
			for b := a + 1; b < len(cols); b++ {
				d := cols[b] - cols[a]

				if i+d >= len(grid) {
					break
				}
				if grid[i+d][cols[a]] && grid[i+d][cols[b]] {
					total++
				}
			}
		}
	}
	return total
}
