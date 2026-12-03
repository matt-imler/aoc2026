package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))

}

func part1(input string) int {
	return countDistance(input)
}

func part2(input string) int {
	return countDistance(reorderInput(input))
}

func countDistance(input string) int {
	currentPosition := 0
	totalDistance := 0

	const colors = "roygbv"

	for _, c := range input {
		val := strings.IndexByte(colors, byte(c))

		totalDistance += distance(currentPosition, val)

		currentPosition = val
	}

	return totalDistance
}

func distance(current, target int) int {
	if current >= target {
		return 6 - current + target
	}
	return target - current
}

func reorderInput(input string) string {
	mapCount := make(map[rune]int)

	var sb strings.Builder

	order := "rvbgyo"

	for _, c := range input {
		mapCount[c]++
	}

	for _, c := range order {
		n := mapCount[c]

		//sb.WriteString(strings.Repeat(string(c), n))
		// or
		for range n {
			sb.WriteRune(c)
		}
	}

	return sb.String()
}
