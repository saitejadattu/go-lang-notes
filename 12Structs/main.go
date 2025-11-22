package main

import "fmt"

type Student struct {
	Id    string
	Name  string
	Stack string
}

func main() {

	student1 := Student{
		Id:    "NAT100",
		Name:  "Karthik",
		Stack: "Go",
	}

	student2 := Student{"NAT1001", "KRISHNA", "GO"}

	fmt.Println(student1)
	fmt.Println(student2.Id)

}
