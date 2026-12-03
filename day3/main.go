package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func readGrid(path string) ([][]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	var grid [][]bool
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue //skip blank lines
		}
		row := make([]bool, len(line))
		for c := 0; c < len(line); c++ {
			row[c] = line[c] == '#'
		}
		grid = append(grid, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return grid, nil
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

	//fmt.Println("Part 1:", part1(input))
	//fmt.Println("Part 2:", part2(input))

}

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}
