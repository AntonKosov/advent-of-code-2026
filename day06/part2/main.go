package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	aocmath "github.com/AntonKosov/advent-of-code-2026/aoc/math"
	"github.com/AntonKosov/advent-of-code-2026/aoc/transform"
)

func main() {
	run(os.Stdin, os.Stdout, map[int]aocmath.Vector2[int]{
		1: aocmath.NewVector2(47, 30),
		2: aocmath.NewVector2(29, 59),
		3: aocmath.NewVector2(56, 35),
	}, 2026)
	fmt.Println()
}

func run(reader io.Reader, writer io.Writer, orientation map[int]aocmath.Vector2[int], targetLigth int) {
	inputData := read(reader)
	answer := process(inputData, orientation, targetLigth)
	fmt.Fprint(writer, answer)
}

func read(reader io.Reader) map[int][]int {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	links := make(map[int][]int, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "-")
		links[transform.StrToInt(parts[0])] = transform.StrToInts(parts[1])
	}

	return links
}

func process(links map[int][]int, orientation map[int]aocmath.Vector2[int], targetLigth int) string {
	graph := buildGraph(links)

	nodes := make(map[int]bool, len(orientation)+1)
	nodes[targetLigth] = true
	for node := range orientation {
		nodes[node] = true
	}

	positions := findPositions(graph, nodes)

	targetPos := findTargetPosition(positions, orientation, targetLigth)

	return fmt.Sprintf("%v,%v", targetPos.X, targetPos.Y)
}

func findTargetPosition(positions, orientation map[int]aocmath.Vector2[int], targetNode int) aocmath.Vector2[int] {
	reflections := []aocmath.Matrix2[int]{
		{{1, 0}, {0, 1}}, // no reflection
		{{0, 1}, {1, 0}}, // y=x
	}

	rotations := []aocmath.Matrix2[int]{
		{{1, 0}, {0, 1}},   // no rotation
		{{0, -1}, {1, 0}},  // 90
		{{-1, 0}, {0, -1}}, // 180
		{{0, 1}, {-1, 0}},  // 270
	}

	for _, reflection := range reflections {
		for _, rotation := range rotations {
			transformation := rotation.Mul(reflection)
			transformedPositions := make(map[int]aocmath.Vector2[int], len(positions))
			for node, pos := range positions {
				transformedPositions[node] = transformation.MulVector2(pos)
			}

			offset := func(idx int) aocmath.Vector2[int] {
				return orientation[idx].Sub(transformedPositions[idx])
			}

			if o := offset(1); o == offset(2) && o == offset(3) {
				return transformedPositions[targetNode].Add(o)
			}
		}
	}

	panic("solution not found")
}

func findPositions(graph map[int][]int, nodes map[int]bool) map[int]aocmath.Vector2[int] {
	result := make(map[int]aocmath.Vector2[int], len(nodes))

	positions := make([][]int, int(math.Sqrt(float64(len(graph)))))
	for i := range len(positions) {
		positions[i] = make([]int, len(positions))
	}

	visited := make(map[int]bool, len(graph))
	fillFirstRow(graph, positions, visited)

	for x, node := range positions[0] {
		if nodes[node] {
			result[node] = aocmath.NewVector2(x, 0)
		}
	}

	for y := 1; y < len(positions); y++ {
		prevRow := positions[y-1]
		for x := range len(positions) {
			for _, adjNode := range graph[prevRow[x]] {
				if visited[adjNode] {
					continue
				}

				if nodes[adjNode] {
					result[adjNode] = aocmath.NewVector2(x, y)
				}

				visited[adjNode] = true
				positions[y][x] = adjNode
			}

		}
	}

	return result
}

func fillFirstRow(graph map[int][]int, positions [][]int, visited map[int]bool) {
	corner := findCorner(graph)
	positions[0][0] = corner
	visited[corner] = true

	for i := 1; i < len(positions); i++ {
		for _, adjNode := range graph[positions[0][i-1]] {
			if len(graph[adjNode]) < 4 && !visited[adjNode] {
				visited[adjNode] = true
				positions[0][i] = adjNode
				break
			}
		}
	}
}

func findCorner(graph map[int][]int) int {
	for node, links := range graph {
		if len(links) == 2 {
			return node
		}
	}

	panic("corner not found")
}

func buildGraph(links map[int][]int) map[int][]int {
	graph := make(map[int][]int, len(links))
	for from, list := range links {
		for _, to := range list {
			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}

	return graph
}
