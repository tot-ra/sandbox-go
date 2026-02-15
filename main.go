package main

import "fmt"

// Add returns the sum of two integers
func Add(a, b int) int {
	return a + b
}

func main() {
	result := Add(1, 1)
	fmt.Printf("1 + 1 = %d\n", result)
}
