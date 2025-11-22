package main

import "fmt"

func main() {
	// Method 1: using var (with type)
	var age int = 21

	// Method 2: type inference (Go guesses the type)
	var name = "Karthik"

	// Method 3: short-hand (only inside functions)
	city := "Hyderabad"

	const pi = 3.14 //we cannot change

	fmt.Println(age, name, city, pi)
}
