package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
	"github.com/AntonKosov/advent-of-code-2026/aoc/transform"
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

func read(reader io.Reader) map[string]Location {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	result := make(map[string]Location, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, " ")
		result[parts[0]] = parseLine(parts[2:])
	}

	return result
}

func process(locations map[string]Location) string {
	cache := make(map[string]math.Vector2[int])

	var lookup func(locationName string) math.Vector2[int]
	lookup = func(locationName string) math.Vector2[int] {
		if l, ok := cache[locationName]; ok {
			return l
		}

		v := locations[locationName].Get(lookup)
		cache[locationName] = v

		return v
	}

	location := lookup("SHOVEL")

	return fmt.Sprintf("%v,%v", location.X, location.Y)
}

func parseLine(parts []string) Location {
	parseLocation := func(idx int) math.Vector2[int] {
		location := strings.Split(parts[idx], ",")
		return math.NewVector2(transform.StrToInt(location[0]), transform.StrToInt(location[1]))
	}

	switch parts[0] {
	case "at":
		return locationAt{location: parseLocation(1)}
	case "between":
		return locationBetween{
			locationName1: parts[1],
			locationName2: parts[3],
		}
	default:
		return locationFrom{
			locationName: parts[2],
			offset:       parseLocation(0),
		}
	}
}

type Location interface {
	Get(func(locationName string) math.Vector2[int]) math.Vector2[int]
}

type locationAt struct {
	location math.Vector2[int]
}

func (l locationAt) Get(func(string) math.Vector2[int]) math.Vector2[int] {
	return l.location
}

type locationFrom struct {
	locationName string
	offset       math.Vector2[int]
}

func (l locationFrom) Get(getter func(string) math.Vector2[int]) math.Vector2[int] {
	return getter(l.locationName).Add(l.offset)
}

type locationBetween struct {
	locationName1 string
	locationName2 string
}

func (l locationBetween) Get(getter func(string) math.Vector2[int]) math.Vector2[int] {
	return getter(l.locationName1).Add(getter(l.locationName2)).Div(2)
}
