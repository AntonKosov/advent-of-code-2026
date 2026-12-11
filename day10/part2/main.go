package main

import (
	"fmt"
	"io"
	"iter"
	"os"
	"slices"
	"strings"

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

func read(reader io.Reader) []Region {
	rawInput := input.Raw(reader)
	rawInput = rawInput[:len(rawInput)-1] // remove the last '\n'
	regionParts := strings.Split(string(rawInput), "\n\n")
	regions := make([]Region, len(regionParts))
	for i, r := range regionParts {
		regions[i] = parseRegion(r)
	}

	return regions
}

func process(regions []Region) int {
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

type Tile rune

const (
	tileStart   Tile = '@'
	tilePath    Tile = '.'
	tileShelter Tile = 'S'

	maxRobots = 12
)

func newRobotsState(positions []math.Vector2[int]) [maxRobots]math.Vector2[int] {
	if len(positions) > maxRobots {
		panic("maxRobots should be increased")
	}

	var result [maxRobots]math.Vector2[int]
	copy(result[:], positions)

	return result
}

type StepState struct {
	Positions []math.Vector2[int]
	Steps     int
	Score     int
}

func newStepState(pos math.Vector2[int], count, score int) StepState {
	positions := make([]math.Vector2[int], count)
	for i := range positions {
		positions[i] = pos
	}

	return StepState{
		Positions: positions,
		Score:     score,
	}
}

type Area struct {
	Tiles [][]Tile
}

type Region struct {
	startPos   math.Vector2[int]
	shelterPos math.Vector2[int]
	areas      []Area
}

func (r Region) CountSteps() int {
	queue := slice.NewPriorityQueue(func(s1, s2 StepState) bool { return s1.Score < s2.Score })
	queue.Push(newStepState(r.startPos, len(r.areas), r.score(0, r.startPos)))
	processedStates := map[[maxRobots]math.Vector2[int]]int{}

	for queue.Len() > 0 {
		stepState := queue.Pop()

		for positions := range r.moves(stepState.Positions) {
			steps := stepState.Steps + 1

			if r.allInShelters(positions) {
				return steps
			}

			robotsState := newRobotsState(positions)
			if processedSteps, ok := processedStates[robotsState]; ok && processedSteps <= steps {
				continue
			}

			processedStates[robotsState] = steps

			score := 0
			for _, pos := range positions {
				score += r.score(steps, pos)
			}

			queue.Push(StepState{
				Positions: positions,
				Steps:     steps,
				Score:     score,
			})
		}
	}

	panic("paths not found")
}

func (r Region) moves(positions []math.Vector2[int]) iter.Seq[[]math.Vector2[int]] {
	return func(yield func([]math.Vector2[int]) bool) {
		for _, dir := range dirs {
			nextPositions := slices.Clone(positions)
			moved := false
			for i, pos := range nextPositions {
				pos := pos.Add(dir)
				if r.areas[i].Tiles[pos.Y][pos.X] == tilePath {
					nextPositions[i] = pos
					moved = true
				}
			}

			if moved {
				if !yield(nextPositions) {
					return
				}
			}
		}
	}
}

func (r Region) score(steps int, pos math.Vector2[int]) int {
	return steps + r.shelterPos.ManhattanDst(pos)
}

func (r Region) allInShelters(positions []math.Vector2[int]) bool {
	for _, pos := range positions {
		if pos != r.shelterPos {
			return false
		}
	}

	return true
}

func parseRegion(str string) Region {
	lines := strings.Split(str, "\n")

	var startColumns []int
	for col, v := range lines[1] {
		if v == rune(tileStart) {
			startColumns = append(startColumns, col)
		}
	}

	lines[1] = strings.ReplaceAll(lines[1], string(tileStart), string(tilePath))
	lines[len(lines)-2] = strings.ReplaceAll(lines[len(lines)-2], string(tileShelter), string(tilePath))

	width := startColumns[1] - startColumns[0] + 1

	areas := make([]Area, len(startColumns))
	for i, col := range startColumns {
		leftWallIdx := col - 1
		rightWallIdx := leftWallIdx + width - 1
		area := Area{Tiles: make([][]Tile, len(lines))}
		for j, line := range lines {
			area.Tiles[j] = []Tile(line[leftWallIdx : rightWallIdx+1])
		}

		areas[i] = area
	}

	return Region{
		startPos:   math.NewVector2(1, 1),
		shelterPos: math.NewVector2(width-2, len(lines)-2),
		areas:      areas,
	}
}
