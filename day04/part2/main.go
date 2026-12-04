package main

import (
	"fmt"
	"io"
	"os"
	"strings"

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

func read(reader io.Reader) string {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]

	return strings.Join(lines, "")
}

func process(barcode string) int {
	for length := 1; length < len(barcode); length++ {
		if correctLength(barcode, length) {
			return length
		}
	}

	return len(barcode)
}

func correctLength(barcode string, length int) bool {
	pattern := make([]*rune, length)
	for i, c := range barcode {
		if c == '?' {
			continue
		}

		idx := i % length
		if pattern[idx] == nil {
			pattern[idx] = &c
			continue
		}

		if c != *pattern[idx] {
			return false
		}
	}

	return true
}
