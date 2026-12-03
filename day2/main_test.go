package main

import "testing"

const example = ``

func TestPart1(t *testing.T) {
	got := part1(example)
	want := 0 // the answer from the puzzle's example
	if got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}
