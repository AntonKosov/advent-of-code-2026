package main

import (
	"fmt"
	"io"
	"iter"
	"maps"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/AntonKosov/advent-of-code-2026/aoc/input"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
	"github.com/AntonKosov/advent-of-code-2026/aoc/math/gaussianelimination"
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

func read(reader io.Reader) []Equation {
	lines := input.Lines(reader)
	lines = lines[:len(lines)-1]
	equations := make([]Equation, len(lines))
	for i, line := range lines {
		equations[i] = parseEquation(line)
	}

	return equations
}

func process(equations []Equation) string {
	pos := findPosition("X", equations)

	return fmt.Sprintf("%v,%v", pos.X, pos.Y)
}

func buildEquationsByName(equations []Equation) map[string][]Equation {
	result := make(map[string][]Equation, len(equations))
	for _, equation := range equations {
		for name := range equation.UsedNames() {
			result[name] = append(result[name], equation)
		}
	}

	return result
}

func findRelatedEquations(
	equationsByName map[string][]Equation,
	positions map[string]math.Vector2[float64],
	targetName string,
) ([]string, map[string]int) {
	unknownVariables := map[string]bool{}
	relatedVariables := map[string]bool{}

	addVariables := func(name string) bool {
		added := false
		for _, equation := range equationsByName[name] {
			for n := range equation.UsedNames() {
				if relatedVariables[n] {
					continue
				}

				added = true
				relatedVariables[n] = true
				if _, ok := positions[n]; !ok {
					unknownVariables[n] = true
				}
			}
		}

		return added
	}

	addVariables(targetName)

	for repeat := true; repeat; {
		repeat = false
		for _, name := range slices.Collect(maps.Keys(unknownVariables)) {
			repeat = repeat || addVariables(name)
		}
	}

	idToName := slices.Collect(maps.Keys(relatedVariables))

	nameToID := make(map[string]int, len(relatedVariables))
	for id, name := range idToName {
		nameToID[name] = id
	}

	return idToName, nameToID
}

func findPosition(targetName string, equations []Equation) math.Vector2[float64] {
	const epsilon = 0.01

	positions := map[string]math.Vector2[float64]{}
	equationsByName := buildEquationsByName(equations)

	for repeats := 0; repeats < 100; repeats++ {
		idToName, nameToID := findRelatedEquations(equationsByName, positions, targetName)

		systemX := findPositionsByAxis(equationsByName, positions, nameToID, true)
		answersX := gaussianelimination.CollectAnswers(systemX, epsilon)

		systemY := findPositionsByAxis(equationsByName, positions, nameToID, false)
		answersY := gaussianelimination.CollectAnswers(systemY, epsilon)

		for id, x := range answersX {
			name := idToName[id]
			if _, ok := positions[name]; ok {
				continue
			}

			if y, ok := answersY[id]; ok {
				v := math.NewVector2(x, y)
				if name == targetName {
					return v
				}

				positions[name] = v
				repeats = 0
			}
		}
	}

	panic("not found")
}

func findPositionsByAxis(
	equationsByName map[string][]Equation,
	positions map[string]math.Vector2[float64],
	nameToID map[string]int,
	xAxis bool,
) [][]float64 {
	system := buildSystemOfEquations(equationsByName, positions, nameToID, xAxis)
	gaussianelimination.Apply(system)

	return system
}

func buildSystemOfEquations(
	equationsByName map[string][]Equation,
	positions map[string]math.Vector2[float64],
	nameToID map[string]int,
	xAxis bool,
) [][]float64 {
	width := len(nameToID) + 1

	system := make([][]float64, 0, len(nameToID))

	valueByAxis := func(pos math.Vector2[float64]) float64 {
		if xAxis {
			return pos.X
		}

		return pos.Y
	}

	systemEquations := make(map[Equation]struct{}, len(nameToID))
	for name := range nameToID {
		if _, ok := positions[name]; ok {
			continue
		}

		for _, equation := range equationsByName[name] {
			systemEquations[equation] = struct{}{}
		}
	}

	for equation := range systemEquations {
		row := make([]float64, width)

		switch exp := equation.Exp.(type) {
		case ExpressionValue:
			row[nameToID[equation.Name]] = 1
			row[width-1] = valueByAxis(exp.Position)
		case ExpressionBetween:
			row[nameToID[equation.Name]] = 2
			row[nameToID[exp.Name1]] = -1
			row[nameToID[exp.Name2]] = -1
		case ExpressionOffset:
			row[nameToID[equation.Name]] = 1
			row[nameToID[exp.Name]] = -1
			row[width-1] = valueByAxis(exp.Offset)
		default:
			panic("unknown type of expression")
		}

		system = append(system, row)
	}

	for i := range len(system) {
		idx := rand.Intn(len(system))
		system[i], system[idx] = system[idx], system[i]
	}

	for name, id := range nameToID {
		if v, ok := positions[name]; ok {
			row := make([]float64, width)
			row[id] = 1
			row[width-1] = valueByAxis(v)
			system = append(system, row)
		}
	}

	return system
}

func parseEquation(line string) Equation {
	parts := strings.Split(line, " ")

	parsePosition := func(idx int) math.Vector2[float64] {
		posParts := strings.Split(parts[idx], ",")

		return math.NewVector2(
			float64(transform.StrToInt(posParts[0])),
			float64(transform.StrToInt(posParts[1])),
		)
	}

	var exp Expression

	switch parts[2] {
	case "at":
		exp = ExpressionValue{Position: parsePosition(3)}
	case "between":
		exp = ExpressionBetween{
			Name1: parts[3],
			Name2: parts[5],
		}
	default:
		exp = ExpressionOffset{
			Name:   parts[4],
			Offset: parsePosition(2),
		}
	}

	return Equation{Name: parts[0], Exp: exp}
}

type Expression interface {
	UsedNames() iter.Seq[string]
}

type Equation struct {
	Name string
	Exp  Expression
}

func (e Equation) UsedNames() iter.Seq[string] {
	return func(yield func(string) bool) {
		if !yield(e.Name) {
			return
		}

		for n := range e.Exp.UsedNames() {
			if !yield(n) {
				return
			}
		}
	}
}

func (e Equation) IsSolved(known map[string]math.Vector2[float64]) bool {
	for name := range e.UsedNames() {
		if _, ok := known[name]; !ok {
			return false
		}
	}

	return true
}

type ExpressionValue struct {
	Position math.Vector2[float64]
}

func (ExpressionValue) UsedNames() iter.Seq[string] {
	return func(yield func(string) bool) {}
}

type ExpressionOffset struct {
	Name   string
	Offset math.Vector2[float64]
}

func (lo ExpressionOffset) UsedNames() iter.Seq[string] {
	return func(yield func(string) bool) {
		yield(lo.Name)
	}
}

type ExpressionBetween struct {
	Name1 string
	Name2 string
}

func (lb ExpressionBetween) UsedNames() iter.Seq[string] {
	return func(yield func(string) bool) {
		if !yield(lb.Name1) {
			return
		}

		yield(lb.Name2)
	}
}
