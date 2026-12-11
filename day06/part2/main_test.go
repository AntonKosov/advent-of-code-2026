package main

import (
	"io"
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(
		t,
		func(r io.Reader, w io.Writer) {
			run(r, w, map[int]math.Vector2[int]{
				1: math.NewVector2(11, 20),
				2: math.NewVector2(10, 22),
				3: math.NewVector2(12, 20),
			}, 7)
		},
		"12,22",
		`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`)
}
