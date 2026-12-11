package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/transform"
)

const part2Offset = 100_000_000_000_000

func main() {
	run(os.Stdin, os.Stdout, part2Offset)
	fmt.Println()
}

func run(reader io.Reader, writer io.Writer, offset uint64) {
	inputData := read(reader, offset)
	answer := process(inputData)
	fmt.Fprint(writer, answer)
}

func read(reader io.Reader, offset uint64) password {
	lines := input.Lines(reader)

	return password{
		seed:   strings.Split(lines[0], ": ")[1],
		start:  offset + transform.StrToUInt64(strings.Split(lines[1], ": ")[1]),
		length: transform.StrToInt(strings.Split(lines[2], ": ")[1]),
	}
}

func process(psw password) string {
	steps := []uint64{0}
	var sb strings.Builder
	for i := range psw.length {
		r := findCharacter(psw, psw.start-1+uint64(i), &steps)
		sb.WriteRune(r)
	}

	return sb.String()
}

func findCharacter(psw password, idx uint64, steps *[]uint64) rune {
	if idx < uint64(len(psw.seed)) {
		return rune(psw.seed[int(idx)])
	}

	extendSteps(idx, steps)

	indexInSteps := idx - uint64(len(psw.seed))

	stepIdx, ok := slices.BinarySearch(*steps, indexInSteps)
	if !ok {
		stepIdx--
	}

	sourceIdx := uint64(stepIdx)
	length := sourceIdx + 1
	prevIdx := sourceIdx + length - 1 - (indexInSteps - (*steps)[stepIdx])

	return findCharacter(psw, prevIdx, steps)
}

func extendSteps(idx uint64, steps *[]uint64) {
	for (*steps)[len(*steps)-1] < idx {
		*steps = append(*steps, uint64(len(*steps))+(*steps)[len(*steps)-1])
	}
}

type password struct {
	seed   string
	start  uint64
	length int
}
