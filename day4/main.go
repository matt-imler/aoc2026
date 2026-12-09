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
	input := string(data)

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	barcodes := parse(input)

	total := 0
	for _, i := range barcodes {
		total += minInstructions(i)
	}

	return total
}

func part2(input string) int {
	// TODO
	return 0
}

func parse(input string) []string {
	return strings.Fields(input)
}

func minInstructions(barcode string) int {
	//bLetters := "roygbv"
	//var total int
	lMap := make(map[rune]bool)

	for _, c := range barcode {
		if c != '?' {
			lMap[c] = true
		}
	}

	uL := len(lMap)

	//if the barcode contains only '?' or one unique letter
	if uL < 2 {
		return 1
	}

	buf := make([]byte, len(barcode))

outer:
	for k := uL; k <= len(barcode); k++ {
		box := buf[:k]
		clear(box)
		//flag := false

		for i := 0; i < len(barcode); i++ {
			if barcode[i] == '?' {
				continue
			}
			if box[i%k] == 0 {
				box[i%k] = barcode[i]
			} else if box[i%k] == barcode[i] {
				continue
			} else {
				continue outer
			}

		}
		return k
	}

	return len(barcode)
}
