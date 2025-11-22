package main

import "fmt"

func main() {



	var n int

	lan := make(map[string]string, n)

	lan["JS"] = "Java Script"
	lan["RB"] = "Ruby"
	lan["PY"] = "Python"

	fmt.Println(lan)
	fmt.Println(lan["JS"])
}
