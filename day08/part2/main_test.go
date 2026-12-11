package main

import (
	"io"
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	runPart1 := func(r io.Reader, w io.Writer) { run(r, w, 0) }
	runPart2 := func(r io.Reader, w io.Writer) { run(r, w, part2Offset) }

	t.Run("existing seed character, first character", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "a", `Seed: abcde
Password start: 1
Password length: 1
`)
	})

	t.Run("existing seed character, non-first character", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "c", `Seed: abcde
Password start: 3
Password length: 1
`)
	})

	t.Run("existing seed characters, multiple characters", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "bcd", `Seed: abcde
Password start: 2
Password length: 3
`)
	})

	t.Run("first character of step 1", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "a", `Seed: abcde
Password start: 6
Password length: 1
`)
	})

	t.Run("both characters of step 2", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "cb", `Seed: abcde
Password start: 7
Password length: 2
`)
	})

	t.Run("example part 1", func(t *testing.T) {
		test.AssertStringInput(t, runPart1, "dceacbed", `Seed: abcde
Password start: 60
Password length: 8
`)
	})

	t.Run("example part 2", func(t *testing.T) {
		test.AssertStringInput(t, runPart2, "edebcaac", `Seed: abcde
Password start: 60
Password length: 8
`)
	})
}
