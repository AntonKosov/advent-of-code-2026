package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/slice"
	"github.com/AntonKosov/advent-of-code-2026/aoc/transform"
)

func main() {
	run(os.Stdin, os.Stdout)
	fmt.Println()
}

func run(reader io.Reader, writer io.Writer) {
	inputData := read(reader)
	answer := process(inputData)
	fmt.Fprint(writer, answer)
}

func read(reader io.Reader) []int {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]

	return slice.Map(lines, func(line string) int { return transform.StrToInt(line) })
}

func process(ids []int) int {
	counts := map[int]int{}
	for _, id := range ids {
		counts[id]++
	}

	sortedCount := slices.Sorted(maps.Values(counts))
	if len(sortedCount) < 4 {
		panic("not enough data")
	}

	slices.Reverse(sortedCount)

	targetCounts := map[int]bool{sortedCount[0]: true, sortedCount[1]: true, sortedCount[2]: true}
	found := 0
	result := 1
	for id, c := range counts {
		if targetCounts[c] {
			result *= id
			found++
			if found == 3 {
				return result
			}
		}
	}

	panic("something went wrong")
}
