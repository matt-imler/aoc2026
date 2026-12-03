package main

import (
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
	fmt.Println("grid size:", rows, "x", cols)

	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid))

}

func part1(grid [][]bool) int {
	return countSquaresV2(grid)
}

func part2(grid [][]bool) int {
	return countRotatedSquares(grid)
}

// part 1 logic

// this version is a slower version of the function
// initial try before re-attempting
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

// more performant version of countSquares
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

// part 2 logic
type point struct{ r, c int }

func findTrees(grid [][]bool) []point {
	var trees []point
	for r := range grid {
		for c, tree := range grid[r] {
			if tree {
				trees = append(trees, point{r, c})
			}
		}
	}
	return trees
}

func countRotatedSquares(grid [][]bool) int {
	total := 0
	gridLen := len(grid)
	trees := findTrees(grid)

	for i := range len(trees) {
		for j := i + 1; j < len(trees); j++ {
			//check if compared points are a valid diagonal and in the subright quadrant
			if !((isDownRightQuad(trees[i], trees[j])) && isValidDiag(trees[i], trees[j])) {
				continue
			}
			//check if the compared points have a valid opposite diagonal
			a, b := calcOppEnds(trees[i], trees[j])
			if !(isValidSetOfPoints(a, b, gridLen)) {
				continue
			}

			//check if opposite points are valid on the grid
			if grid[a.r][a.c] && grid[b.r][b.c] {
				total++
			}
		}
	}
	return total
}

func calcDelta(p1, p2 point) (dr, dc int) {
	return p2.r - p1.r, p2.c - p1.c
}

func isValidDiag(p1, p2 point) bool {
	dr, dc := calcDelta(p1, p2)
	return (dr+dc)%2 == 0
}

func isDownRightQuad(p1, p2 point) bool {
	return (p2.r > p1.r) && (p2.c >= p1.c)
}

func isValidSetOfPoints(p1, p2 point, gLen int) bool {
	return (p1.c >= 0 && p1.c < gLen) && (p1.r >= 0 && p1.r < gLen) && (p2.c >= 0 && p2.c < gLen) && (p2.r >= 0 && p2.r < gLen)
}

func calcOppEnds(p1, p2 point) (point, point) {
	dr, dc := calcDelta(p1, p2)
	return point{(p1.r + (dr-dc)/2), (p1.c + (dr+dc)/2)}, point{(p1.r + (dr+dc)/2), (p1.c + (dc-dr)/2)}
}
