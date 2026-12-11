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

func main() {
	run(os.Stdin, os.Stdout)
	fmt.Println()
}

func run(reader io.Reader, writer io.Writer) {
	inputData := read(reader)
	answer := process(inputData)
	fmt.Fprint(writer, answer)
}

func read(reader io.Reader) password {
	lines := input.Lines(reader)

	return password{
		seed:   strings.Split(lines[0], ": ")[1],
		start:  transform.StrToInt(strings.Split(lines[1], ": ")[1]),
		length: transform.StrToInt(strings.Split(lines[2], ": ")[1]),
	}
}

func process(psw password) string {
	seed := []rune(psw.seed)
	for i := 0; len(seed) < psw.start+psw.length; i++ {
		s := slices.Clone(seed[i : i+i+1])
		slices.Reverse(s)
		seed = append(seed, s...)
	}

	return string(seed[psw.start-1 : psw.start-1+psw.length])
}

type password struct {
	seed   string
	start  int
	length int
}
