package main

import "fmt"

func main() {

	name := "Printf"

	fmt.Println("Hello Go")
	fmt.Print("Hello go ")
	fmt.Printf("Hello from %s ", name)
}

//go run filename
//go run main.go
//go mod init name - to initiliaze
//go mod tidy - to download all required packages
