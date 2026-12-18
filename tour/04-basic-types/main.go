package main

import (
	"fmt"
	"math/cmplx"
)

// Grouped variable declaration.
// These variables are declared outside main(),
// so they can be accessed by other functions in this package.
var (
	// bool represents a boolean value: true or false.
	ToBe bool = false

	// uint64 is an unsigned 64-bit integer.
	// << is the left shift operator.
	// 1 << 64 means 2 to the power of 64.
	// Subtracting 1 gives the maximum value of uint64.
	MaxInt uint64 = 1<<64 - 1

	// complex128 represents a complex number.
	// A complex number has a real part and an imaginary part.
	// cmplx.Sqrt() calculates the square root of a complex number.
	// The square root of (-5 + 12i) is (2 + 3i).
	z complex128 = cmplx.Sqrt(-5 + 12i)
)

func main() {
	var isTodayChristmas bool = false
	var name string = "Echo"
	var int int = 26
	var a rune = 'x'
	var pi float64 = 3.14

	fmt.Println(isTodayChristmas, name, int, a, pi)

	// %T prints the variable's type.
	// %v prints the variable's value.
	// \n moves to the next line.
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)

	// Prints the type and maximum value of uint64.
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)

	// Prints the type and calculated complex number.
	fmt.Printf("Type: %T Value: %v\n", z, z)
}

/*
bool

string

int  int8  int16  int32  int64
uint uint8 uint16 uint32 uint64 uintptr

byte // alias for uint8

rune // alias for int32
     // represents a Unicode code point

float32 float64

complex64 complex128
*/
