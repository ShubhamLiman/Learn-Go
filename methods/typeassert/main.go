package main

import "fmt"

func main() {
	var x any = 42
	n := x.(int)
	fmt.Println(n + 1)
	f, ok := x.(float64)
	fmt.Println(f, ok)
	b, ok := x.(bool)
	fmt.Println(b)
}
