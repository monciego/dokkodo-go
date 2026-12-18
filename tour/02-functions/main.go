package main

import "fmt"

// add receives two integers (a and b)
// and returns their sum as an integer.
func add(a int, b int) int {
	return a + b
}

// Multiple return values:
// swap receives two strings and returns two strings.
// It swaps their positions before returning them.
func swap(x, y string) (string, string) {
	return y, x
}

// Named return values:
// j and h are named integer return values.
// They behave like variables declared inside the function.
func split(sum int) (j, h int) {
	// Calculate j: 4/9 of sum.
	j = sum * 4 / 9

	// Calculate h: whatever remains after subtracting j.
	h = sum - j

	// Naked return:
	// Returns the current values of j and h.
	return
}

func main() {
	// Call add with 5 and 10.
	// Prints: 15
	fmt.Println(add(5, 10))

	// Call swap with two strings.
	// The returned values are assigned to b and c.
	// b = "World", c = "Hello"
	b, c := swap("Hello", "World")
	fmt.Println(b, c)

	// Call split with 17.
	// j = 7, h = 10
	// Prints: 7 10
	fmt.Println(split(17))
}
