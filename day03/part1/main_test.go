package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExampleOneSquare(t *testing.T) {
	test.AssertStringInput(t, run, "1", `#...#
.....
.....
.....
#...#
`)

	test.AssertStringInput(t, run, "1", `.#..#
.....
.....
.#..#
.....
`)

	test.AssertStringInput(t, run, "1", `.....
.....
.##..
.##..
.....
`)

	test.AssertStringInput(t, run, "1", `#.###
.##.#
##.##
.#.#.
.##.#
`)
}

func TestExampleTwoSquares(t *testing.T) {
	test.AssertStringInput(t, run, "2", `#..#
.##.
.##.
#..#
`)

	test.AssertStringInput(t, run, "2", `#...#
.....
..#.#
.....
#.#.#
`)

	test.AssertStringInput(t, run, "2", `#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`)

	test.AssertStringInput(t, run, "2", `.##..
.##.#
.....
#.##.
..##.
`)
}

func TestExampleFiveSquares(t *testing.T) {
	test.AssertStringInput(t, run, "5", `#.#.#
.....
#.#.#
.....
#.#.#
`)
}

func TestExample30Squares(t *testing.T) {
	test.AssertStringInput(t, run, "30", `#####
#####
#####
#####
#####
`)
}
