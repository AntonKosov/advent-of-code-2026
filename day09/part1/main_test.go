package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample0(t *testing.T) {
	test.AssertStringInput(t, run, "50104", `...
.#.
...
`)
}

func TestExample1(t *testing.T) {
	test.AssertStringInput(t, run, "50104", `F-7
|#|
L-J
`)
}

func TestExample2(t *testing.T) {
	test.AssertStringInput(t, run, "290521", `...#..
......
F...F.
L..7..
......
...#..
`)
}

func TestExample3(t *testing.T) {
	test.AssertStringInput(t, run, "1853455", `..........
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
