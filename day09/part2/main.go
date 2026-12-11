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
	union := NewUnion(grid)
	if !dfs(grid, &union, 0) {
		panic("solution not found")
	}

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

func dfs(grid [][]rune, union *Union, startIdx int) bool {
	if startIdx == len(grid)*len(grid[0]) {
		return true
	}

	pos := math.NewVector2(startIdx%len(grid[0]), startIdx/len(grid))

	if grid[pos.Y][pos.X] != tileDamaged {
		return dfs(grid, union, startIdx+1)
	}

	hardConnections, softConnections := findConnections(grid, pos)

	for pattern, tile := range connectionTile {
		if hardConnections&pattern == hardConnections && (hardConnections|softConnections)&pattern == pattern {
			grid[pos.Y][pos.X] = tile
			connectedPositions := make([]math.Vector2[int], 0, 2)
			for _, dir := range tileDirs[tile] {
				cp := pos.Add(dir)
				if definedTile[grid[cp.Y][cp.X]] {
					connectedPositions = append(connectedPositions, cp)
				}
			}

			if len(connectedPositions) == 2 {
				if union.IsSameCircut(connectedPositions[0], connectedPositions[1]) {
					// the existing circut and the unlinked (current) one
					if union.CountCircuts() == 2 {
						return true
					}

					continue
				}
			}

			unionCopy := union.Clone()
			for _, cp := range connectedPositions {
				unionCopy.Unite(pos, cp)
			}

			if dfs(grid, &unionCopy, startIdx+1) {
				return true
			}
		}
	}

	grid[pos.Y][pos.X] = tileDamaged

	return false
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

		hardConnections, softConnections := findConnections(grid, pos)
		var connections uint8
		if math.BitsCount(hardConnections) == 2 {
			connections = hardConnections
		} else {
			connections = hardConnections | softConnections
		}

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

func positionInRange(grid [][]rune, p math.Vector2[int]) bool {
	return p.Y >= 0 && p.Y < len(grid) && p.X >= 0 && p.X < len(grid[p.Y])
}

func findConnections(grid [][]rune, pos math.Vector2[int]) (hardConnections, softConnections uint8) {
	detect := func(offset math.Vector2[int], connected map[rune]bool, connection uint8) {
		p := pos.Add(offset)
		if !positionInRange(grid, p) {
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

	return hardConnections, softConnections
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
	above         math.Vector2[int]
	below         math.Vector2[int]
	left          math.Vector2[int]
	right         math.Vector2[int]
	allDirections []math.Vector2[int]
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
	connectionTile map[uint8]rune
	connectedAbove map[rune]bool
	connectedBelow map[rune]bool
	connectedLeft  map[rune]bool
	connectedRight map[rune]bool

	definedTile map[rune]bool

	basePrintingTime map[rune]uint64

	tileDirs map[rune][2]math.Vector2[int]
)

func init() {
	above = math.NewVector2(0, -1)
	below = math.NewVector2(0, 1)
	left = math.NewVector2(-1, 0)
	right = math.NewVector2(1, 0)
	allDirections = []math.Vector2[int]{above, below, left, right}

	tileDirs = map[rune][2]math.Vector2[int]{
		tileVertical:   {above, below},
		tileAboveRight: {above, right},
		tileAboveLeft:  {above, left},
		tileHorizontal: {left, right},
		tileBelowRight: {below, right},
		tileBelowLeft:  {below, left},
	}

	connectionTile = map[uint8]rune{
		connectionAbove | connectionBelow: tileVertical,
		connectionAbove | connectionRight: tileAboveRight,
		connectionAbove | connectionLeft:  tileAboveLeft,
		connectionLeft | connectionRight:  tileHorizontal,
		connectionBelow | connectionRight: tileBelowRight,
		connectionBelow | connectionLeft:  tileBelowLeft,
	}

	definedTile = make(map[rune]bool, len(tileDirs))
	for t := range tileDirs {
		definedTile[t] = true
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

type Union struct {
	width        int
	obstructions []bool
	parents      []int
}

func NewUnion(grid [][]rune) Union {
	length := len(grid) * len(grid[0])
	u := Union{
		width:        len(grid[0]),
		obstructions: make([]bool, length),
		parents:      make([]int, length),
	}

	for i := range u.parents {
		u.parents[i] = i
	}

	for y, row := range grid {
		for x, tile1 := range row {
			pos1 := math.NewVector2(x, y)

			if !definedTile[tile1] {
				if tile1 == tileObstruction {
					u.obstructions[u.positionToIndex(pos1)] = true
				}

				continue
			}

			for _, dir := range tileDirs[tile1] {
				pos2 := pos1.Add(dir)
				tile2 := grid[pos2.Y][pos2.X]
				if !definedTile[tile2] {
					continue
				}

				u.Unite(pos1, pos2)
			}
		}
	}

	return u
}

func (u *Union) positionToIndex(pos math.Vector2[int]) int {
	return pos.Y*u.width + pos.X
}

func (u *Union) root(idx int) int {
	if idx != u.parents[idx] {
		u.parents[idx] = u.root(u.parents[idx])
	}

	return u.parents[idx]
}

func (u *Union) Unite(pos1, pos2 math.Vector2[int]) {
	pos1Idx := u.positionToIndex(pos1)
	pos2Idx := u.positionToIndex(pos2)
	pos1Root := u.root(pos1Idx)
	pos2Root := u.root(pos2Idx)

	u.parents[pos1Root] = pos2Root
}

func (u *Union) Clone() Union {
	return Union{
		width:        u.width,
		obstructions: u.obstructions,
		parents:      slices.Clone(u.parents),
	}
}

func (u *Union) IsSameCircut(pos1, pos2 math.Vector2[int]) bool {
	pos1Idx := u.positionToIndex(pos1)
	pos1Root := u.root(pos1Idx)

	pos2Idx := u.positionToIndex(pos2)
	pos2Root := u.root(pos2Idx)

	return pos1Root == pos2Root
}

func (u *Union) CountCircuts() int {
	count := 0
	for idx, parentIdx := range u.parents {
		if idx == parentIdx && !u.obstructions[idx] {
			count++
		}
	}

	return count
}
