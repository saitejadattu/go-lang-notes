package main

import "fmt"

func main() {

	var age int

	fmt.Scanln(&age)

	if age > 18 { //if age:= 18; age >18
		fmt.Println("You are an adult")
	} else if age == 18 {
		println("Not an adult")
	} else {
		println("Not an adult")
	}
}
