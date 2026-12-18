package main

import "fmt"

// Pi is a constant that holds the value of 3.14.
// Constants are declared using the const keyword.
const Pi = 3.14

func main() {
	// Declare a string constant inside the function.
	// Constants cannot be changed after declaration.
	const World = "世界"

	fmt.Println("Hello", World)
	fmt.Println("Happy", Pi, "Day")

	// Declare a boolean constant.
	// Constants can hold string, numeric, and boolean values.
	const Truth = true

	fmt.Println("Go rules?", Truth)
}
