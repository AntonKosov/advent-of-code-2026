package math

type Matrix2[T IntNumbers | FloatNumbers] [2][2]T

func (m Matrix2[T]) Mul(am Matrix2[T]) Matrix2[T] {
	var result Matrix2[T]
	for row := range 2 {
		for col := range 2 {
			var v T
			for i := range 2 {
				v += m[row][i] * am[i][col]
			}

			result[row][col] = v
		}
	}

	return result
}

func (m Matrix2[T]) MulVector2(v Vector2[T]) Vector2[T] {
	return NewVector2(
		m[0][0]*v.X+m[0][1]*v.Y,
		m[1][0]*v.X+m[1][1]*v.Y,
	)
}
