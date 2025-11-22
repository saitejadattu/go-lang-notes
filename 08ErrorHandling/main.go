package main

import (
	"errors"
	"fmt"
)

func div(a, b float64) (float64, error) {

	if b == 0 {
		return 0, errors.New("Cannot divide by zero") //errors package new method
	} else {
		return a / b, nil
	}

}

func main() {

	d, error := div(10, 0)

	if error != nil {

		fmt.Println("Error :", error)

	} else {
		fmt.Println(d)
	}

}
