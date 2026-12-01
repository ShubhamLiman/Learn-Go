package main

import "fmt"

func applyTwice(f func(int) int, n int) int {
	return f(f(n))
}
func negate(x int) int {
	return -x
}
func main() {
	addThree := func(x int) int {
		return x + 3
	}
	fmt.Println(applyTwice(addThree, 10))
	fmt.Println(applyTwice(negate, 7))
	fmt.Println(applyTwice(func(x int) int {
		return x * 10
	}, 2))
}
