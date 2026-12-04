package main

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	test.AssertStringInput(t, run, "16", `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`)
}
