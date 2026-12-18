package main

import "fmt"

// Declare numeric constants.
// Untyped numeric constants don't have a fixed type until a context requires one.
const (
	// Shift the binary value 1 to the left by 100 positions.
	// This creates a very large integer constant (2^100).
	// Untyped constants can represent values beyond the limits of regular integer types.
	Big = 1 << 100

	// Shift Big to the right by 99 positions.
	// This divides the value by 2^99, resulting in 2.
	Small = Big >> 99
)

// needInt accepts an int argument.
// An untyped numeric constant can be passed if its value fits in an int.
func needInt(x int) int {
	return x*10 + 1
}

// needFloat accepts a float64 argument.
// Untyped numeric constants can also be used as float64 if their values are representable.
func needFloat(x float64) float64 {
	return x * 0.1
}

func main() {
	// Small is an untyped integer constant (2).
	// Go converts it to int when passed to needInt.
	fmt.Println(needInt(Small))

	// Small is converted to float64 when passed to needFloat.
	fmt.Println(needFloat(Small))

	// Big is a huge untyped integer constant.
	// Go represents it as float64 when passed to needFloat.
	fmt.Println(needFloat(Big))
}
