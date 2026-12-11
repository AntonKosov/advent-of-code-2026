package main

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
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

func read(reader io.Reader) []region {
	lines := input.Lines(reader)
	var regions []region
	var r region
	for _, line := range lines {
		if line == "" {
			regions = append(regions, r)
			r = region{}
			continue
		}

		row := []tile(line)
		for x, t := range row {
			if t == tileStart {
				r.StartPositions = append(r.StartPositions, math.NewVector2(x, len(r.Area)))
				row[x] = tilePath
			}
		}

		r.Area = append(r.Area, row)
	}

	return regions
}

func process(regions []region) int {
	result := 1

	for _, r := range regions {
		result *= r.CountSteps()
	}

	return result
}

var dirs []math.Vector2[int]

func init() {
	dirs = []math.Vector2[int]{
		math.NewVector2(0, 1),
		math.NewVector2(0, -1),
		math.NewVector2(1, 0),
		math.NewVector2(-1, 0),
	}
}

type tile rune

const (
	tileStart   tile = '@'
	tileCrystal tile = '#'
	tilePath    tile = '.'
	tileShelter tile = 'S'
)

type region struct {
	Area           [][]tile
	StartPositions []math.Vector2[int]
}

func (r region) CountSteps() int {
	steps := 0
	for _, pos := range r.StartPositions {
		steps += countStepsFromPosition(r.Area, pos)
	}

	return steps
}

func countStepsFromPosition(area [][]tile, startPos math.Vector2[int]) int {
	workArea := make([][]tile, len(area))
	for i, row := range area {
		workArea[i] = slices.Clone(row)
	}

	steps := 0
	positions := map[math.Vector2[int]]struct{}{startPos: {}}
	for len(positions) > 0 {
		steps++
		nextPositions := make(map[math.Vector2[int]]struct{}, len(positions))
		for pos := range positions {
			if workArea[pos.Y][pos.X] != tilePath {
				continue
			}

			workArea[pos.Y][pos.X] = tileCrystal

			for _, dir := range dirs {
				nextPos := pos.Add(dir)
				switch workArea[nextPos.Y][nextPos.X] {
				case tileCrystal:
					continue
				case tilePath:
					nextPositions[nextPos] = struct{}{}
				case tileShelter:
					return steps
				default:
					panic("unexpected tile")
				}
			}
		}

		positions = nextPositions
	}

	panic("shelter is not reachable")
}
