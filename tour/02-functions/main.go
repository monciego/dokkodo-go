package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

// multiple results
func swap(x, y string) (string, string) {
	return y, x
}

// named return values
func split(sum int) (j, h int) {
	j = sum * 4 / 9
	h = sum - j
	return
}

func main() {
	fmt.Println(add(5, 10))
	b, c := swap("Hello", "World")
	fmt.Println(b, c)
	fmt.Println(split(17))
}
