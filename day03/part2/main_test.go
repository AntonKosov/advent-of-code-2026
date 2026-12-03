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

	test.AssertStringInput(t, run, "1", `.#...
....#
.....
#....
...#.
`)

	test.AssertStringInput(t, run, "1", `..#..
.....
#...#
.....
..#..
`)

	test.AssertStringInput(t, run, "1", `....#..
.......
#......
.......
......#
.......
..#....
`)
}

func TestExampleFiveSquares(t *testing.T) {
	test.AssertStringInput(t, run, "5", `#.###
.##.#
##.##
.#.#.
.##.#
`)
}

func TestExampleSixSquares(t *testing.T) {
	test.AssertStringInput(t, run, "6", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`)

	test.AssertStringInput(t, run, "6", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`)
}

func TestExample30Squares(t *testing.T) {
	test.AssertStringInput(t, run, "196", `#######
#######
#######
#######
#######
#######
#######
`)
}
