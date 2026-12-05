package utils

// Number defines a type constraint that includes all integer & floating-point types.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// AbsoluteValue - Helper function to calculate the absolute value
func AbsoluteValue[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func PositiveMod(val int, n int) int {
	return ((val % n) + n) % n
}

// Multiply takes any number of arguments of type T (where T is a Number)
// Returns the product as type T.
func Multiply[T Number](nums ...T) T {
	if len(nums) == 0 {
		return 0
	}
	var total T = 1
	for _, n := range nums {
		total *= n
	}
	return total
}

// Add takes any number of arguments of type T (where T is a Number)
// Returns the sum of all Numbers as type T
func Add[T Number](nums ...T) T {
	var total T = 0
	for _, n := range nums {
		total += n
	}
	return total
}

// SumMapKeys calculates the sum of all keys in the given map.
// N is the type of the keys (must satisfy the Number constraint).
// V is the type of the values (can be any type) -- Not used in the calculation
func SumMapKeys[N Number, V any](m map[N]V) N {
	var total N = 0
	for k := range m {
		total += k
	}
	return total
}
