package main

import (
	"fmt"
	"io"
	"os"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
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

func read(reader io.Reader) []rune {
	return []rune(input.Lines(reader)[0])
}

func process(program []rune) int {
	dst := distances([]rune("roygbv"))
	distance := 0
	currentPoint := 'r'
	for _, p := range program {
		distance += dst[currentPoint][p]
		currentPoint = p
	}

	return distance
}

func distances(way []rune) map[rune]map[rune]int {
	dst := make(map[rune]map[rune]int, len(way))
	for i, p := range way {
		dstTo := make(map[rune]int, len(way))
		for j := range len(way) {
			idx := (i + j + 1) % len(way)
			dstTo[way[idx]] = j + 1
		}

		dst[p] = dstTo
	}

	return dst
}
