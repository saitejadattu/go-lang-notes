package main

import "fmt"

func main() {

	var n int
	fmt.Scanln(&n)
	slice := make([]int, n)

	for i := 0; i < n; i++ {

		fmt.Scanln(&slice[i])

	}
	fmt.Println(slice)
}
