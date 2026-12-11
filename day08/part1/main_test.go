package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(t, run, "dceacbed", `Seed: abcde
Password start: 60
Password length: 8
`)
}
