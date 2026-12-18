package main

import "fmt"

// GLOBAL VARIABLES
// Declared outside functions, so they can be accessed
// by functions within this package.

var isStudent, isStudying, isLearning bool

// Declares three boolean variables.
// Their default value is false because bool's zero value is false.

var sport = "Basketball"

// Go automatically infers the type as string.
// You don't need to explicitly write: var sport string = "Basketball"

var a, b int = 3, 26

// Declares two integer variables with explicit types.
// a = 3 and b = 26.

func main() {
	// LOCAL VARIABLE
	// Declared inside main(), so its scope is limited to main().

	var num int
	// Declares an integer without assigning a value.
	// Go automatically gives it its zero value: 0.

	var x, y, z, j, h = 13.14, false, true, "Batman", 1103
	// Declares multiple variables with different types.
	// Go automatically infers each variable's type:
	// x = float64
	// y = bool
	// z = bool
	// j = string
	// h = int

	fruit := "Apple"
	// Short variable declaration.
	// Automatically declares fruit and infers its type as string.
	// This syntax can only be used inside functions.

	// Print the local num and global boolean variables.
	fmt.Println(num, isStudent, isStudent, isLearning)

	// Print the global sport variable.
	fmt.Println(sport)

	// Print the global integer variables.
	fmt.Println(a, b)

	// Print variables with different inferred types.
	fmt.Println(x, y, z, j, h)

	// Print the local fruit variable.
	fmt.Println(fruit)
}

// https://go.dev/tour/basics/9
