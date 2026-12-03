package main

import (
	"fmt"
	"io"
	"os"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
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
	height, width := len(trees), len(trees[0])
	positionInRange := func(v math.Vector2[int]) bool {
		return v.X >= 0 && v.X < width && v.Y >= 0 && v.Y < height
	}

	for r1, row := range trees {
		for c1 := range row {
			if !trees[r1][c1] {
				continue
			}

			p1 := math.NewVector2(c1, r1)
			for c2 := c1 + 1; c2 < width; c2++ {
				for r2 := r1; r2 < height; r2++ {
					if !trees[r2][c2] {
						continue
					}

					p2 := math.NewVector2(c2, r2)

					offset := p2.Sub(p1).RotateRight()

					p3 := p2.Add(offset)
					if !positionInRange(p3) || !trees[p3.Y][p3.X] {
						continue
					}

					p4 := p1.Add(offset)
					if !positionInRange(p4) || !trees[p4.Y][p4.X] {
						continue
					}

					squares++
				}
			}
		}
	}

	return squares
}
