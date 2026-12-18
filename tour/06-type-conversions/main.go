package main

import (
	"fmt"
	"math"
)

func main() {
	// Declare an integer and initialize it with 26.
	a := 26

	// Convert the integer value of a to float64.
	b := float64(a)

	// %T prints the type of a variable.
	fmt.Printf("a type is %T\n", b)

	// Print the value of b.
	fmt.Println(b)

	// Declare two integer variables and initialize them.
	var x, y int = 3, 4

	// Convert the result to float64 before passing it to math.Sqrt().
	// math.Sqrt() calculates the square root of a number.
	var f float64 = math.Sqrt(float64(x*x + y*y))

	// Convert the float64 result to uint.
	var z uint = uint(f)

	// Print the types of x and f.
	fmt.Printf("x type: %T\nf type is %T\n", x, f)

	// Print the type of z.
	fmt.Printf("z type is %T\n", z)
}
