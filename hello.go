package main

import "fmt"

func main() {
	fmt.Println("Hello, Go World!")
	fmt.Println("Go installation is working perfectly!")

	// Test some basic Go features
	name := "Aakash"
	version := "1.24.7"

	fmt.Printf("Welcome %s! You're running Go version %s\n", name, version)

	// Test a simple function
	result := addNumbers(100, 20)
	fmt.Printf("100 + 20 = %d\n", result)

	// Test a slice
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("Numbers: %v\n", numbers)
	fmt.Printf("Sum of numbers: %d\n", sumSlice(numbers))
}

func addNumbers(a, b int) int {
	return a + b
}

func sumSlice(numbers []int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}
