package main

import (
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"strconv"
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

func read(reader io.Reader) []button {
	input := strings.Split(input.Lines(reader)[0], " ")
	buttons := make([]button, len(input))
	for i, s := range input {
		buttons[i] = parseButton(s)
	}

	return buttons
}

func process(buttons []button) uint64 {
	sum := uint64(0)
	for number := range possibleOptions(buttons) {
		sum += number
	}

	return sum
}

func possibleOptions(buttons []button) iter.Seq[uint64] {
	options := map[uint64]struct{}{0: {}}
	for {
		nextOptions := maps.Clone(options)
		for num := range options {
			for _, b := range buttons {
				result := b(num)
				if result < 10_000 {
					nextOptions[result] = struct{}{}
				}
			}
		}

		if len(options) == len(nextOptions) {
			return maps.Keys(options)
		}

		options = nextOptions
	}
}

type button func(in uint64) uint64

func parseButton(s string) button {
	s = s[1 : len(s)-1]

	switch s {
	case "oct":
		return func(in uint64) uint64 { return transform.StrToUInt64(strconv.FormatUint(in, 8)) }
	case "bksp":
		return func(in uint64) uint64 { return in / 10 }
	}

	if len(s) == 1 {
		digit := transform.StrToUInt64(s)
		return func(in uint64) uint64 { return in*10 + digit }
	}

	switch s[0] {
	case '/':
		digit := transform.StrToUInt64(s[1:])
		return func(in uint64) uint64 { return in / digit }
	case '*':
		digit := transform.StrToUInt64(s[1:])
		return func(in uint64) uint64 { return in * digit }
	}

	parts := strings.Split(s, "->")
	from := transform.StrToUInt64(parts[0])
	to := transform.StrToUInt64(parts[1])

	return func(in uint64) uint64 {
		if in == 0 && from == 0 {
			return to
		}

		result := uint64(0)
		for mul := uint64(1); in > 0; mul *= 10 {
			lastDigit := in % 10
			in /= 10
			if lastDigit == from {
				lastDigit = to
			}

			result += lastDigit * mul
		}

		return result
	}
}
