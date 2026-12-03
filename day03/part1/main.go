package main

import (
	"fmt"
	"io"
	"os"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/slice"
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

func read(reader io.Reader) [][]bool {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	trees := make([][]bool, len(lines))
	for i, line := range lines {
		trees[i] = slice.Map([]rune(line), func(p rune) bool { return p == '#' })
	}

	return trees
}

func process(trees [][]bool) int {
	squares := 0
	rows := compressRows(trees)
	for rowIdx1, columns := range rows {
		for c1, colIdx1 := range columns {
			for c2 := c1 + 1; c2 < len(columns); c2++ {
				colIdx2 := columns[c2]
				rowIdx2 := rowIdx1 + colIdx2 - colIdx1
				if rowIdx2 >= len(trees) {
					break
				}

				if trees[rowIdx2][colIdx1] && trees[rowIdx2][colIdx2] {
					squares++
				}
			}
		}
	}

	return squares
}

func compressRows(trees [][]bool) [][]int {
	rows := make([][]int, len(trees))
	for i, r := range trees {
		var row []int
		for j, p := range r {
			if p {
				row = append(row, j)
			}
		}

		rows[i] = row
	}

	return rows
}
