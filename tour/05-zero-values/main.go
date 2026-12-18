package main

import "fmt"

// Zero Values
// Variables declared without an explicit initial value are given their zero value.

func main() {
	var i int     // 0
	var f float64 // 0
	var b bool    // false
	var s string  // "" (empty string)

	fmt.Printf("%v %v %v %q\n", i, f, b, s)
}
