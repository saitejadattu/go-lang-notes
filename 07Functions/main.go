package main

import "fmt"

// Function with no parameters and no return
func greet() {
	fmt.Println("Hello from greet function!")
}

// Function with parameters and no return
func add(a int, b int) {
	fmt.Printf("Sum of %d and %d is: %d\n", a, b, a+b)
}

// Function with parameters and single return value
func mul(a int, b int) int {
	return a * b
}

// Function with multiple return values
func multiple(a int, b int) (int, int) {
	return a * b, a + b
}

func main() {
	// Calling greet
	greet()

	// Calling add
	add(10, 4)

	// Calling mul
	mulResult := mul(10, 4)
	fmt.Printf("Multiplication of 10 and 4 is: %d\n", mulResult)

	// Calling multiple
	mulVal, sumVal := multiple(10, 4)
	fmt.Printf("From multiple function -> Multiplication: %d, Sum: %d\n", mulVal, sumVal)
}
