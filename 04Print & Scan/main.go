package main

import "fmt"

func main() {
	// Declare variables
	var name string
	var age int
	var cgpa float64
	var isStudent bool
	var grade rune // rune is a character (Unicode code point)

	// Input section
	fmt.Println("Enter details:")

	fmt.Print("Name: ")
	fmt.Scan(&name)

	fmt.Print("Age: ")
	fmt.Scan(&age)

	fmt.Print("CGPA: ")
	fmt.Scan(&cgpa)

	fmt.Print("Are you a student? (true/false): ")
	fmt.Scan(&isStudent)

	fmt.Print("Enter your grade (A/B/C...): ")
	fmt.Scanf(" %c", &grade) // notice the space before %c to skip newline

	// Output section
	fmt.Println("\n--- Output ---")
	fmt.Printf("Name: %s (type: %T)\n", name, name)
	fmt.Printf("Age: %d (type: %T)\n", age, age)
	fmt.Printf("CGPA: %.2f (type: %T)\n", cgpa, cgpa)
	fmt.Printf("Student: %t (type: %T)\n", isStudent, isStudent)
	fmt.Printf("Grade: %c (Unicode: %U, type: %T)\n", grade, grade, grade)

	// Extra formatting
	fmt.Printf("\nHex of Age: %x\n", age)
	fmt.Printf("Pointer of Name: %p\n", &name)
}
