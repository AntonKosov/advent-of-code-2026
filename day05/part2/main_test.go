package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(t, run, "35332647", "[9] [*9] [/2] [1->9] [oct] [bksp]")
}
