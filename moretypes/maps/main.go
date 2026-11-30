package main

import "fmt"

func main() {
	ages := make(map[string]int)
	ages["Ravi"] = 12
	ages["Asha"] = 15
	ages["Ravi"] = 13
	fmt.Println(ages)
	fmt.Println(len(ages), ages["Asha"])

	empty := make(map[string]int)
	// var empty map[string]int // this creates a panic
	fmt.Println(empty, len(empty))
	empty["Meera"] = 9
	fmt.Println(empty)
}
