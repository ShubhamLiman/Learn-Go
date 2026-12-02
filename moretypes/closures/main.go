package main

import "fmt"

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
func main() {
	// next := makeCounter()
	// fmt.Println(next())
	// fmt.Println(next())
	// fmt.Println(next())
	a := makeCounter()
	b := makeCounter()
	fmt.Println(a(), a(), b(), a(), b())
}
