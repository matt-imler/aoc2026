package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1] // e.g. `go run . sample.txt`
	}

	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	// TODO
	return 0
}

func part2(input string) int {
	// TODO
	return 0
}
