package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample1(t *testing.T) {
	test.AssertStringInput(t, run, "662985", `...#..
......
F...F.
L..7..
......
...#..
`)
}

func TestExample3(t *testing.T) {
	test.AssertStringInput(t, run, "2663193", `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`)
}
