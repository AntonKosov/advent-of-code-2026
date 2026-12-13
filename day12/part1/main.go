package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
)

const depth = 9

func main() {
	run(os.Stdin, os.Stdout, depth)
	fmt.Println()
}

func run(reader io.Reader, writer io.Writer, depth int) {
	inputData := read(reader)
	answer := process(inputData, depth)
	fmt.Fprint(writer, answer)
}

func read(reader io.Reader) map[rune]Room {
	inBytes := input.Raw(reader)
	in := string(inBytes[:len(inBytes)-1])
	unparsedRooms := strings.Split(in, "\n\n\n")
	rooms := make(map[rune]Room, len(unparsedRooms))
	for _, ur := range unparsedRooms {
		name, r := parseRoom(ur)
		rooms[name] = r
	}

	return rooms
}

func process(rooms map[rune]Room, depth int) uint64 {
	cache := Cache{}
	addMundane(rooms, cache)

	dst, ok := minDistance('T', depth, dirLeft, dirRight, rooms, cache)
	if !ok {
		panic("path not found")
	}

	return dst - 1
}

func minDistance(
	name rune, depth int, entryDir, exitDir Direction, rooms map[rune]Room, cache Cache,
) (uint64, bool) {
	cacheKey := CacheKey{RoomName: name, Depth: depth}
	distances, ok := cache[cacheKey]
	if !ok {
		distances = findRecursiveDistances(name, depth, rooms, cache)
		cache[cacheKey] = distances
	}

	exists := distances[entryDir]
	dst, ok := exists[exitDir]

	return dst, ok
}

func findRecursiveDistances(
	name rune, depth int, rooms map[rune]Room, cache Cache,
) map[Direction]Exits {
	result := make(map[Direction]Exits, 4)
	for _, dir := range dirs {
		result[dir] = findMinRecursiveDistances(name, depth, rooms, dir, cache)
	}

	return result
}

func findMinRecursiveDistances(
	name rune, depth int, rooms map[rune]Room, entryDir Direction, cache Cache,
) Exits {
	room := rooms[name].Recursive
	length := len(room)
	centre := length / 2

	doorwayUp := math.NewVector2(centre, 0)
	doorwayRight := math.NewVector2(length-1, centre)
	doorwayDown := math.NewVector2(centre, length-1)
	doorwayLeft := math.NewVector2(0, centre)

	dirToDoorway := map[Direction]math.Vector2[int]{
		dirUp:    doorwayUp,
		dirRight: doorwayRight,
		dirDown:  doorwayDown,
		dirLeft:  doorwayLeft,
	}

	doorwayToDir := make(map[math.Vector2[int]]Direction, len(dirToDoorway))
	for d, p := range dirToDoorway {
		doorwayToDir[p] = d
	}

	wantedDoorways := map[math.Vector2[int]]bool{
		dirToDoorway[oppositeDir(entryDir)]:  true,
		dirToDoorway[entryDir.RotateLeft()]:  true,
		dirToDoorway[entryDir.RotateRight()]: true,
	}

	type State struct {
		position math.Vector2[int]
		entryDir Direction
		distance uint64
	}

	exits := make(Exits, 3)
	visited := make(map[math.Vector2[int]]bool, len(room)*len(room)/2)
	states := []State{{
		position: dirToDoorway[entryDir],
		entryDir: entryDir,
		distance: 0,
	}}
	for len(states) > 0 {
		nextStates := make([]State, 0, len(states))
		for _, state := range states {
			statePos := state.position

			if visited[statePos] {
				continue
			}

			visited[statePos] = true
			stateName := room[statePos.Y][statePos.X]

			if wantedDoorways[statePos] {
				exitDir := doorwayToDir[state.position]
				dst, ok := minDistance(stateName, depth-1, state.entryDir, exitDir, rooms, cache)
				if ok {
					exits[exitDir] = state.distance + dst
				}
			}

			for _, dir := range dirs {
				pos := statePos.Add(dir)
				if pos.Y < 0 || pos.Y >= len(room) || pos.X < 0 || pos.X >= len(room[pos.Y]) {
					continue
				}

				if visited[pos] {
					continue
				}

				dst, ok := minDistance(stateName, depth-1, state.entryDir, dir, rooms, cache)
				if !ok {
					continue
				}

				nextStates = append(nextStates, State{
					position: pos,
					entryDir: oppositeDir(dir),
					distance: state.distance + dst,
				})
			}
		}

		states = nextStates
	}

	return exits
}

type Cache map[CacheKey]map[Direction]Exits

type CacheKey struct {
	RoomName rune
	Depth    int
}

type Exits map[Direction]uint64

type Direction = math.Vector2[int]

func oppositeDir(dir Direction) Direction {
	return dir.Mul(-1)
}

var (
	dirUp, dirRight, dirDown, dirLeft Direction

	dirs []Direction
)

func init() {
	dirUp = Direction(math.NewVector2(0, -1))
	dirRight = Direction(math.NewVector2(1, 0))
	dirDown = Direction(math.NewVector2(0, 1))
	dirLeft = Direction(math.NewVector2(-1, 0))

	dirs = []Direction{dirUp, dirRight, dirDown, dirLeft}
}

type Room struct {
	Recursive [][]rune
	Mundane   [][]rune
}

func parseRoom(s string) (rune, Room) {
	parts := strings.Split(s, "\n\n")

	parse := func(idx int) [][]rune {
		lines := strings.Split(parts[idx], "\n")
		m := make([][]rune, len(lines))
		for i, line := range lines {
			m[i] = []rune(line)
		}

		return m
	}

	return rune(parts[0][6]), Room{
		Recursive: parse(1),
		Mundane:   parse(2),
	}
}

func addMundane(rooms map[rune]Room, cache Cache) {
	for name, r := range rooms {
		key := CacheKey{RoomName: name, Depth: 0}
		value := findMundaneDistances(r.Mundane)
		cache[key] = value
	}
}

func findMundaneDistances(mundane [][]rune) map[Direction]Exits {
	length := len(mundane)
	centre := length / 2

	doorwayUp := math.NewVector2(centre, 0)
	doorwayRight := math.NewVector2(length-1, centre)
	doorwayDown := math.NewVector2(centre, length-1)
	doorwayLeft := math.NewVector2(0, centre)

	doorways := []math.Vector2[int]{
		doorwayUp,
		doorwayRight,
		doorwayDown,
		doorwayLeft,
	}

	doorwayToDir := map[math.Vector2[int]]Direction{
		doorwayUp:    dirUp,
		doorwayRight: dirRight,
		doorwayDown:  dirDown,
		doorwayLeft:  dirLeft,
	}

	dirToDoorway := make(map[Direction]math.Vector2[int], len(doorwayToDir))
	for p, d := range doorwayToDir {
		dirToDoorway[d] = p
	}

	result := make(map[Direction]Exits, 4)
	for _, dir := range dirs {
		distances := findMinMundaneDistances(mundane, dirToDoorway[dir], doorways)

		exits := Exits{}
		for i, doorway := range doorways {
			if dst := distances[i]; dst > 1 {
				exits[doorwayToDir[doorway]] = dst
			}
		}

		result[dir] = exits
	}

	return result
}

func findMinMundaneDistances(mundane [][]rune, entry math.Vector2[int], doorways []math.Vector2[int]) [4]uint64 {
	visited := make(map[math.Vector2[int]]uint64, len(mundane)*len(mundane)/2)

	steps := uint64(0)
	positions := []math.Vector2[int]{entry}
	for len(positions) > 0 {
		steps++
		nextPositions := make([]math.Vector2[int], 0, len(positions))
		for _, pos := range positions {
			if _, ok := visited[pos]; ok {
				continue
			}

			visited[pos] = steps

			for _, dir := range dirs {
				nextPos := pos.Add(dir)

				if nextPos.Y >= 0 && nextPos.Y < len(mundane) && nextPos.X >= 0 && nextPos.X < len(mundane[nextPos.Y]) &&
					mundane[nextPos.Y][nextPos.X] == '.' {
					if _, ok := visited[nextPos]; !ok {
						nextPositions = append(nextPositions, nextPos)
					}
				}
			}
		}

		positions = nextPositions
	}

	var distances [4]uint64
	for i, d := range doorways {
		distances[i] = visited[d]
	}

	return distances
}
