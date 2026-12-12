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

func read(reader io.Reader) []Command {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	commands := make([]Command, len(lines))
	for i, line := range lines {
		commands[i] = parseCommand(line)
	}

	return commands
}

func process(commands []Command) int64 {
	values := newValues(2026)
	for _, command := range slices.Backward(commands) {
		values.ExecuteCommand(command)
	}

	return values.Count()
}

type Range struct {
	From int64
	To   int64
}

func newRange(from, to int64) Range {
	if from > to {
		panic("incorrect range")
	}

	return Range{From: from, To: to}
}

func (r Range) Count() int64 {
	return r.To - r.From + 1
}

func (r Range) String() string {
	return fmt.Sprintf("[%v, %v]", r.From, r.To)
}

func rangeCmp(r1, r2 Range) int {
	if r1.From < r2.From {
		return -1
	}

	if r1.From > r2.From {
		return 1
	}

	if r1.To < r2.To {
		return -1
	}

	if r1.To > r2.To {
		return 1
	}

	return 0
}

type Values struct {
	ranges []Range
}

func newValues(startValue int64) *Values {
	return &Values{
		ranges: []Range{newRange(startValue, startValue)},
	}
}

func (v *Values) replaceRanges(ranges []Range) {
	slices.SortFunc(ranges, rangeCmp)

	v.ranges = make([]Range, 0, len(ranges))
	v.ranges = append(v.ranges, ranges[0])

	for i := 1; i < len(ranges); i++ {
		prevRange := &v.ranges[len(v.ranges)-1]
		nextRange := ranges[i]
		if prevRange.To < nextRange.From-1 {
			v.ranges = append(v.ranges, nextRange)
			continue
		}

		prevRange.To = nextRange.To
	}
}

func (v *Values) Count() int64 {
	var count int64

	for _, r := range v.ranges {
		count += r.Count()
	}

	return count
}

func (v *Values) ExecuteCommand(command Command) {
	newRanges := make([]Range, 0, len(v.ranges))

	for _, r := range v.ranges {
		var prevRange Range

		switch command.Op {
		case '+':
			prevRange = newRange(r.From-command.Value, r.To-command.Value)
		case '-':
			prevRange = newRange(command.Value-r.To, command.Value-r.From)
		default:
			panic("unknown operation")
		}

		cond := command.Cond
		if cond == nil {
			newRanges = append(newRanges, prevRange)
			continue
		}

		switch cond.Op {
		case '<':
			if prevRange.From < cond.Value {
				newRanges = append(newRanges, newRange(prevRange.From, min(prevRange.To, cond.Value-1)))
			}

			if r.To >= cond.Value {
				newRanges = append(newRanges, newRange(max(r.From, cond.Value), r.To))
			}
		case '>':
			if prevRange.To > cond.Value {
				newRanges = append(newRanges, newRange(max(prevRange.From, cond.Value+1), prevRange.To))
			}

			if r.From <= cond.Value {
				newRanges = append(newRanges, newRange(r.From, min(r.To, cond.Value)))
			}
		default:
			panic("unknown comparison")
		}
	}

	v.replaceRanges(newRanges)
}

type Condition struct {
	Op    rune
	Value int64
}

type Command struct {
	Cond  *Condition
	Op    rune
	Value int64
}

func parseCommand(str string) Command {
	parts := strings.Split(str, " ")

	cmd := Command{Op: rune(parts[3][0])}

	if parts[2] == "acc" {
		cmd.Value = transform.StrToInt64(parts[4])
	} else {
		cmd.Value = transform.StrToInt64(parts[2])
	}

	if len(parts) > 5 {
		cmd.Cond = &Condition{
			Op:    rune(parts[7][0]),
			Value: transform.StrToInt64(parts[8]),
		}
	}

	return cmd
}
