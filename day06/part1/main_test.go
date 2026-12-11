package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(t, run, "6", `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`)
}
