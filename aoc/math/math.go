package math

type IntNumbers interface {
	~int8 | ~uint8 | ~int | ~uint16 | ~uint32 | ~int64 | ~uint64
}

type FloatNumbers interface {
	~float32 | ~float64
}

func Abs[T IntNumbers | FloatNumbers](v T) T {
	if v < 0 {
		return -v
	}

	return v
}

func Mod(a, b int) int {
	return (a%b + b) % b
}

func Sign[T IntNumbers | FloatNumbers](v T) int {
	if v == 0 {
		return 0
	}

	if v < 0 {
		return -1
	}

	return 1
}

func GCD[T IntNumbers](nums ...T) T {
	if len(nums) < 2 {
		panic("incorrect number of parameters")
	}

	a, b := nums[0], nums[1]
	if len(nums) > 2 {
		b = GCD(nums[1:]...)
	}

	for b != 0 {
		a, b = b, a%b
	}

	return a
}

func LCM[T IntNumbers](nums ...T) T {
	if len(nums) < 2 {
		panic("incorrect number of parameters")
	}

	a, b := nums[0], nums[1]
	if len(nums) > 2 {
		b = LCM(nums[1:]...)
	}

	return a * b / GCD(a, b)
}

func BitsCount[T IntNumbers](value T) int {
	count := 0
	for value != 0 {
		count++
		value = value & (value - 1)
	}

	return count
}
