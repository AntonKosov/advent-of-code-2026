package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(t, run, "193050", `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`)
}
