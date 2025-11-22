package main

import "fmt"

func main() {

	var pass [4]int

	for i := 0; i <= 4; i++ {

		fmt.Printf("Enter digit %d of password :", i)

		fmt.Scan(&pass[i])
	}

	fmt.Println(pass)

}
