package main

import (
	"fmt"
	"io"
	"os"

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

func read(reader io.Reader) [][]rune {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	return grid
}

func process(grid [][]rune) uint64 {
	deduce(grid)

	return calcTime(grid)
}

func calcTime(grid [][]rune) uint64 {
	var sum uint64
	for y, row := range grid {
		for x, t := range row {
			sum += basePrintingTime[t] * (1 + uint64(y) + 1000*uint64(x))
		}
	}

	return sum
}

func deduce(grid [][]rune) {
	damagedTiles := collectDamagedTiles(grid)
	for len(damagedTiles) > 0 {
		var pos math.Vector2[int]
		for p := range damagedTiles {
			pos = p
			break
		}

		delete(damagedTiles, pos)
		if grid[pos.Y][pos.X] != tileDamaged {
			continue
		}

		connections := findConnections(grid, pos)
		if t, ok := connectionTile[connections]; ok {
			grid[pos.Y][pos.X] = t

			if pos.X > 0 {
				damagedTiles[pos.Add(left)] = struct{}{}
			}

			if pos.X < len(grid[pos.Y])-1 {
				damagedTiles[pos.Add(right)] = struct{}{}
			}

			if pos.Y > 0 {
				damagedTiles[pos.Add(above)] = struct{}{}
			}

			if pos.Y < len(grid)-1 {
				damagedTiles[pos.Add(below)] = struct{}{}
			}
		}
	}
}

func findConnections(grid [][]rune, pos math.Vector2[int]) uint8 {
	var hardConnections uint8
	var softConnections uint8

	detect := func(offset math.Vector2[int], connected map[rune]bool, connection uint8) {
		p := pos.Add(offset)
		if p.Y < 0 || p.Y >= len(grid) || p.X < 0 || p.X >= len(grid[p.Y]) {
			return
		}

		t := grid[p.Y][p.X]
		if t == tileDamaged {
			softConnections |= connection
		} else if connected[t] {
			hardConnections |= connection
		}
	}

	detect(left, connectedRight, connectionLeft)
	detect(right, connectedLeft, connectionRight)
	detect(above, connectedBelow, connectionAbove)
	detect(below, connectedAbove, connectionBelow)

	if math.BitsCount(hardConnections) == 2 {
		return hardConnections
	}

	return hardConnections | softConnections
}

func collectDamagedTiles(grid [][]rune) map[math.Vector2[int]]struct{} {
	damaged := map[math.Vector2[int]]struct{}{}
	for y, row := range grid {
		for x, t := range row {
			if t == tileDamaged {
				damaged[math.NewVector2(x, y)] = struct{}{}
			}
		}
	}

	return damaged
}

var (
	above math.Vector2[int]
	below math.Vector2[int]
	left  math.Vector2[int]
	right math.Vector2[int]
)

const (
	connectionLeft uint8 = 1 << iota
	connectionRight
	connectionAbove
	connectionBelow
)

const (
	tileObstruction rune = '#'
	tileDamaged     rune = '.'
	tileVertical    rune = '|'
	tileHorizontal  rune = '-'
	tileBelowRight  rune = 'F'
	tileBelowLeft   rune = '7'
	tileAboveRight  rune = 'L'
	tileAboveLeft   rune = 'J'
)

var (
	connectionTile   map[uint8]rune
	connectedAbove   map[rune]bool
	connectedBelow   map[rune]bool
	connectedLeft    map[rune]bool
	connectedRight   map[rune]bool
	basePrintingTime map[rune]uint64
)

func init() {
	above = math.NewVector2(0, -1)
	below = math.NewVector2(0, 1)
	left = math.NewVector2(-1, 0)
	right = math.NewVector2(1, 0)

	connectionTile = map[uint8]rune{
		connectionAbove | connectionBelow: tileVertical,
		connectionAbove | connectionRight: tileAboveRight,
		connectionAbove | connectionLeft:  tileAboveLeft,
		connectionLeft | connectionRight:  tileHorizontal,
		connectionBelow | connectionRight: tileBelowRight,
		connectionBelow | connectionLeft:  tileBelowLeft,
	}

	connectedAbove = map[rune]bool{
		tileVertical:   true,
		tileAboveRight: true,
		tileAboveLeft:  true,
	}

	connectedBelow = map[rune]bool{
		tileVertical:   true,
		tileBelowLeft:  true,
		tileBelowRight: true,
	}

	connectedLeft = map[rune]bool{
		tileHorizontal: true,
		tileAboveLeft:  true,
		tileBelowLeft:  true,
	}

	connectedRight = map[rune]bool{
		tileHorizontal: true,
		tileAboveRight: true,
		tileBelowRight: true,
	}

	basePrintingTime = map[rune]uint64{
		tileVertical:   2,
		tileHorizontal: 3,
		tileBelowRight: 5,
		tileBelowLeft:  7,
		tileAboveRight: 11,
		tileAboveLeft:  13,
	}
}
