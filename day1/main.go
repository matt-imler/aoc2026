package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	descending = false
	ascending  = true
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
	counts := createCountMap(input)
	keys := sortIDsByCount(counts, descending)

	product, err := retProduct(keys, 3)
	if err != nil {
		panic(err)
	}
	return product
}

func part2(input string) int {
	counts := createCountMap(input)
	keys := sortIDsByCount(counts, ascending)

	product, err := retProduct(keys, 3)
	if err != nil {
		panic(err)
	}
	return product
}

func createCountMap(input string) map[int]int {
	ids := strings.Fields(input)
	counts := make(map[int]int)

	for _, s := range ids {
		id, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}
	return counts
}

func sortIDsByCount(cMap map[int]int, asc bool) []int {
	keys := []int{}
	for id := range cMap {
		keys = append(keys, id)
	}

	sort.Slice(keys, func(i, j int) bool {
		if asc {
			return cMap[keys[i]] < cMap[keys[j]]
		}
		return cMap[keys[i]] > cMap[keys[j]]
	})

	return keys
}

func retProduct(cSlice []int, nMult int) (int, error) {
	if nMult > len(cSlice) {
		return 0, fmt.Errorf("need %d IDs, only have %d", nMult, len(cSlice))
	}
	product := 1
	for _, id := range cSlice[:nMult] {
		product *= id
	}
	return product, nil
}

/*
	//take in inputs and make the counts hashmap
	ids := strings.Fields(input)
	counts := make(map[int]int)

	//increment the count values for ids
	for _, s := range ids {
		id, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	//fill a new slice with just the count values
	keys := []int{}
	for id := range counts {
		keys = append(keys, id)
	}

	sort.Slice(keys, func(i int, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	product := 1
	nmult := 3
	for _, id := range keys[:nmult] {
		product *= id
	}

	fmt.Println(product)

	return product
*/
