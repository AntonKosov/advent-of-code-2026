package main

import (
	"fmt"
	"io"
	"iter"
	"maps"
	"math"
	"os"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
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

func process(links map[int][]int) int {
	graph := buildGraph(links)
	corner := findCorner(graph)
	diagonal1 := findDiagonalNodesFromCorner(graph, corner)
	adjCorner := findAdjacentCorner(graph, corner, maps.Keys(diagonal1))
	diagonal2 := findDiagonalNodesFromCorner(graph, adjCorner)

	return findIntersection(diagonal1, diagonal2)
}

func findIntersection(nodes1, nodes2 map[int]bool) int {
	for node := range nodes1 {
		if nodes2[node] {
			return node
		}
	}

	panic("intersection not found")
}

func findAdjacentCorner(graph map[int][]int, corner int, nodes iter.Seq[int]) int {
	for node := range nodes {
		if corner != node && len(graph[node]) == 2 {
			return node
		}
	}

	panic("adjacent corner not found")
}

func findDiagonalNodesFromCorner(graph map[int][]int, start int) map[int]bool {
	visited := make(map[int]bool, len(graph))
	visited[start] = true
	currentNodes := map[int]bool{start: true}
	count := int(math.Sqrt(float64(len(graph))))

	for range count - 1 {
		nextNodes := make(map[int]bool, len(currentNodes)*2)
		for node := range currentNodes {
			for _, adjNode := range graph[node] {
				if visited[adjNode] {
					continue
				}

				visited[adjNode] = true
				nextNodes[adjNode] = true
			}
		}

		currentNodes = nextNodes
	}

	return currentNodes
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
