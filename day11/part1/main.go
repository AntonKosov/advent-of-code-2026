package main

import (
	"fmt"
	"io"
	"os"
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

func read(reader io.Reader) []command {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	commands := make([]command, len(lines))
	for i, line := range lines {
		commands[i] = parseCommand(line)
	}

	return commands
}

func process(commands []command) int64 {
	acc := int64(2026)
	for _, c := range commands {
		c.Execute(&acc)
	}

	return acc
}

type condition struct {
	op    rune
	value int64
}

type command struct {
	cond  *condition
	op    rune
	value int64
}

func (c command) Execute(acc *int64) {
	if cnd := c.cond; cnd != nil {
		switch cnd.op {
		case '<':
			if *acc >= cnd.value {
				return
			}
		case '>':
			if *acc <= cnd.value {
				return
			}
		default:
			panic("unknown comparison")
		}
	}

	switch c.op {
	case '+':
		*acc += c.value
	case '-':
		*acc = c.value - *acc
	default:
		panic("unknown operation")
	}
}

func parseCommand(str string) command {
	parts := strings.Split(str, " ")

	cmd := command{op: rune(parts[3][0])}

	if parts[2] == "acc" {
		cmd.value = transform.StrToInt64(parts[4])
	} else {
		cmd.value = transform.StrToInt64(parts[2])
	}

	if len(parts) > 5 {
		cmd.cond = &condition{
			op:    rune(parts[7][0]),
			value: transform.StrToInt64(parts[8]),
		}
	}

	return cmd
}
