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
	counts := map[rune]int{}
	for _, r := range program {
		counts[r]++
	}

	distance := 0
	lastIdx := 0
	order := []rune("rvbgyo") // the order in which the robot should go
	for i, p := range order {
		count := counts[p]
		if count == 0 {
			continue
		}

		distance += len(order) - (i - lastIdx)
		distance += len(order) * (count - 1)

		lastIdx = i
	}

	return distance
}
