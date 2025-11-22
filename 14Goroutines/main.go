package main

import (
	"fmt"
	"time"
)

func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Number:", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	// Start a goroutine
	go printNumbers()

	// Main goroutine work
	for i := 'A'; i <= 'E'; i++ {
		fmt.Println("Letter:", string(i))
		time.Sleep(500 * time.Millisecond)
	}

	// Give time for goroutines to finish
	time.Sleep(3 * time.Second)
}
