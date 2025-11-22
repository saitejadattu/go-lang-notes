package main

import "fmt"

func main() {

	//------------ Basic For Loop ------------
	fmt.Println("Basic For Loop:")
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	//------ For as While ---------------------
	fmt.Println("\nFor as While Loop:")
	for j := 1; j <= 5; { // note the semicolon is omitted
		fmt.Println(j)
		j++
	}

	//------ Infinite Loop with Break ----------
	fmt.Println("\nInfinite Loop with Break:")
	for {
		fmt.Println("This will run only once because of break")
		break // exit the loop
	}
}
