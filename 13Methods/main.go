package main

import "fmt"

type Student struct {
	Id    string
	Name  string
	Stack string
}

func (s Student) DisplayInfo() {
	fmt.Printf("ID: %s, Name: %s, Stack: %s\n", s.Id, s.Name, s.Stack)
}

func (s *Student) UpdateStack(newStack string) {
	s.Stack = newStack
	fmt.Printf("--- Stack updated for %s ---\n", s.Name)
}

func main() {

	student1 := Student{
		Id:    "NAT100",
		Name:  "Karthik",
		Stack: "Go",
	}

	fmt.Println("Initial Info:")
	student1.DisplayInfo()

	fmt.Println("\nUpdating stack...")
	student1.UpdateStack("Go & Redis")

	fmt.Println("\nFinal Info:")
	student1.DisplayInfo()
}
