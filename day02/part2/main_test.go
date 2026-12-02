package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample1(t *testing.T) {
	test.AssertStringInput(t, run, "32", "rybryb")
}

func TestExample2(t *testing.T) {
	test.AssertStringInput(t, run, "33", "vrvbvg")
}

func TestExample3(t *testing.T) {
	test.AssertStringInput(t, run, "55", "groovyyoyo")
}

func TestExample4(t *testing.T) {
	test.AssertStringInput(t, run, "103", "roygbvroygbvroygbv")
}
