package gaussianelimination_test

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/math/gaussianelimination"
)

func TestApply(t *testing.T) {
	test := func(system, expectedSystem [][]float64) {
		gaussianelimination.Apply(system)

		for y, row := range system {
			for x, v := range row {
				if v != expectedSystem[y][x] {
					t.Fatalf("expected: %v, actual: %v", expectedSystem, system)
				}
			}
		}
	}

	t.Run("single solution", func(t *testing.T) {
		test([][]float64{
			{2, 1, -1, 8},
			{-3, -1, 2, -11},
			{-2, 1, 2, -3},
		}, [][]float64{
			{1, 0, 0, 2},
			{0, 1, 0, 3},
			{0, 0, 1, -1},
		})
	})

	t.Run("more equations than unknowns", func(t *testing.T) {
		test([][]float64{
			{2, 1, -1, 8},
			{0, 4, -2, 14},
			{-3, -1, 2, -11},
			{-2, 1, 2, -3},
		}, [][]float64{
			{1, 0, 0, 2},
			{0, 1, 0, 3},
			{0, 0, 1, -1},
			{0, 0, 2, -2},
		})
	})

	t.Run("unknown with any solution", func(t *testing.T) {
		test([][]float64{
			{2, 0, -1, 8},
			{-3, 0, 2, -11},
			{-2, 0, 2, -3},
		}, [][]float64{
			{1, 0, 0, 6.5},
			{0, 0, 0, 0},
			{0, 0, 1, 5},
		})
	})
}

func TestCollectAnswers(t *testing.T) {
	test := func(system [][]float64, expectedResult map[int]float64) {
		actualResult := gaussianelimination.CollectAnswers(system, 0.1)

		if len(actualResult) != len(expectedResult) {
			t.FailNow()
		}

		for k, v := range actualResult {
			if v != expectedResult[k] {
				t.FailNow()
			}
		}
	}

	t.Run("all answers", func(t *testing.T) {
		test([][]float64{
			{1, 0, 0, 8},
			{0, 1, 0, -1},
			{0, 0, 1, 3},
		}, map[int]float64{0: 8, 1: -1, 2: 3})
	})

	t.Run("missing solution", func(t *testing.T) {
		test([][]float64{
			{1, 0, 0, 8},
			{0, 0, 0, 0},
			{0, 0, 1, 3},
		}, map[int]float64{0: 8, 2: 3})
	})

	t.Run("unknown solutions", func(t *testing.T) {
		test([][]float64{
			{1, 0, 0, 8},
			{0, 0, 0, 0},
			{0, 1, 1, 3},
		}, map[int]float64{0: 8})
	})

	t.Run("more unknowns than equations", func(t *testing.T) {
		test([][]float64{
			{1, 0, 0, 0, 8},
			{0, 1, 0, 1, 5},
			{0, 0, 1, 0, 3},
		}, map[int]float64{0: 8, 2: 3})
	})

	t.Run("epsilon", func(t *testing.T) {
		test([][]float64{
			{1.05, 0.01, 0, 0, 8},
			{0, 0.95, 0, 1, 5},
			{0, 0, 1, 0.02, 3},
		}, map[int]float64{0: 8, 2: 3})
	})
}
