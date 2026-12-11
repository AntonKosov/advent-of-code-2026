package math_test

import (
	"testing"

	"github.com/AntonKosov/advent-of-code-2026/aoc/math"
)

func TestMul(t *testing.T) {
	m1 := math.Matrix2[int]{{2, -1}, {3, 4}}
	m2 := math.Matrix2[int]{{1, 5}, {2, -3}}

	mul := m1.Mul(m2)

	if mul != (math.Matrix2[int]{{0, 13}, {11, 3}}) {
		t.Error(mul)
	}
}

func TestMulVector2(t *testing.T) {
	t.Run("rotation", func(t *testing.T) {
		v := math.NewVector2(1, 0)

		t.Run("0", func(t *testing.T) {
			if r := (math.Matrix2[int]{{1, 0}, {0, 1}}).MulVector2(v); r != math.NewVector2(1, 0) {
				t.Error(r)
			}
		})

		t.Run("90", func(t *testing.T) {
			if r := (math.Matrix2[int]{{0, -1}, {1, 0}}).MulVector2(v); r != math.NewVector2(0, 1) {
				t.Error(r)
			}
		})

		t.Run("180", func(t *testing.T) {
			if r := (math.Matrix2[int]{{-1, 0}, {0, -1}}).MulVector2(v); r != math.NewVector2(-1, 0) {
				t.Error(r)
			}
		})

		t.Run("270", func(t *testing.T) {
			if r := (math.Matrix2[int]{{0, 1}, {-1, 0}}).MulVector2(v); r != math.NewVector2(0, -1) {
				t.Error(r)
			}
		})
	})

	t.Run("scaling", func(t *testing.T) {
		v := math.NewVector2(2, 5)

		if r := (math.Matrix2[int]{{3, 0}, {0, 4}}).MulVector2(v); r != math.NewVector2(6, 20) {
			t.Error(r)
		}
	})

	t.Run("reflection", func(t *testing.T) {
		v := math.NewVector2(2, 3)

		t.Run("x-axis", func(t *testing.T) {
			if r := (math.Matrix2[int]{{1, 0}, {0, -1}}).MulVector2(v); r != math.NewVector2(2, -3) {
				t.Error(r)
			}
		})

		t.Run("y-axis", func(t *testing.T) {
			if r := (math.Matrix2[int]{{-1, 0}, {0, 1}}).MulVector2(v); r != math.NewVector2(-2, 3) {
				t.Error(r)
			}
		})

		t.Run("y=x", func(t *testing.T) {
			if r := (math.Matrix2[int]{{0, 1}, {1, 0}}).MulVector2(v); r != math.NewVector2(3, 2) {
				t.Error(r)
			}
		})

		t.Run("y=-x", func(t *testing.T) {
			if r := (math.Matrix2[int]{{0, -1}, {-1, 0}}).MulVector2(v); r != math.NewVector2(-3, -2) {
				t.Error(r)
			}
		})
	})
}
