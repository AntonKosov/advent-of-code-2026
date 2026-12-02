package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample1(t *testing.T) {
	test.AssertStringInput(t, run, "16", "obbvb")
}

func TestExample2(t *testing.T) {
	test.AssertStringInput(t, run, "11", "roygbv")
}

func TestExample3(t *testing.T) {
	test.AssertStringInput(t, run, "30", "vbgyor")
}

func TestExample4(t *testing.T) {
	test.AssertStringInput(t, run, "35", "vvvvvv")
}
