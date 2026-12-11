package gaussianelimination

import "math"

// GaussianElimination applies Gaussian Elimination algorithm to the provided system of equations.
func Apply(system [][]float64) {
	validate(system)

	forwardElimination(system)
	backSubstitution(system)
	rowsNormalization(system)
}

// Collect found answers. The key is the column index.
func CollectAnswers(system [][]float64, epsilon float64) map[int]float64 {
	validate(system)

	answers := map[int]float64{}

nextRow:
	for i := range min(len(system), len(system[0])-1) {
		row := system[i]

		if math.Abs(row[i]-1) > epsilon {
			continue
		}

		for j := range len(row) - 1 {
			if j == i {
				continue
			}

			if math.Abs(row[j]) > epsilon {
				continue nextRow
			}
		}

		answers[i] = row[len(row)-1]
	}

	return answers
}

func rowsNormalization(system [][]float64) {
	count := min(len(system), len(system[0])-1)

	for i := range count {
		row := system[i]

		d := row[i]
		if d == 0 {
			continue
		}

		for k := i + 1; k < len(row); k++ {
			row[k] /= d
		}

		row[i] = 1
	}
}

func backSubstitution(system [][]float64) {
	count := min(len(system), len(system[0])-1)

	for i := count - 1; i > 0; i-- {
		rowI := system[i]
		if rowI[i] == 0 {
			rowI[len(rowI)-1] = 0
			continue
		}

		for j := i - 1; j >= 0; j-- {
			rowJ := system[j]
			mul := rowJ[i] / rowI[i]
			for k := i + 1; k < len(rowJ); k++ {
				rowJ[k] -= rowI[k] * mul
			}

			rowJ[i] = 0
		}
	}
}

func forwardElimination(system [][]float64) {
	count := min(len(system), len(system[0])-1)

	for i := range count - 1 {
		rowI := system[i]
		if rowI[i] == 0 {
			idx, found := findRowWithValue(system, i+1, i)
			if !found {
				continue
			}

			system[i], system[idx] = system[idx], system[i]
			rowI = system[i]
		}

		for j := i + 1; j < len(system); j++ {
			rowJ := system[j]
			if rowJ[i] == 0 {
				continue
			}

			mul := rowJ[i] / rowI[i]
			for k := i + 1; k < len(rowJ); k++ {
				rowJ[k] -= rowI[k] * mul
			}

			rowJ[i] = 0
		}
	}
}

func findRowWithValue(system [][]float64, startIdx, column int) (int, bool) {
	for i := startIdx; i < len(system); i++ {
		if system[i][column] != 0 {
			return i, true
		}
	}

	return 0, false
}

func validate(system [][]float64) {
	if len(system) == 0 {
		panic("empty system of equations")
	}

	if len(system[0]) < 2 {
		panic("too short equations")
	}

	for i := 1; i < len(system); i++ {
		if len(system[i-1]) != len(system[i]) {
			panic("equations must have the same length")
		}
	}
}
