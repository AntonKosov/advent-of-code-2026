package main

import (
	"io"
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/test"
)

func TestExample(t *testing.T) {
	const example = `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

	t.Run("depth 1", func(t *testing.T) {
		test.AssertStringInput(t, func(r io.Reader, w io.Writer) { run(r, w, 1) }, "40", example)
	})

	t.Run("required depth", func(t *testing.T) {
		test.AssertStringInput(t, func(r io.Reader, w io.Writer) { run(r, w, depth) }, "19472200", example)
	})
}
