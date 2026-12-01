package main

import "fmt"

func main() {
	scores := map[string]int{
		"asha": 10,
		"ravi": 0,
	}
	scores["meena"] = 15
	scores["asha"] = 12
	delete(scores, "ravi")
	fmt.Println(scores)
	r, ok := scores["ravi"]
	fmt.Println(r, ok)
	if m, ok := scores["meena"]; ok {
		fmt.Println("meena has", m)
	}

}
