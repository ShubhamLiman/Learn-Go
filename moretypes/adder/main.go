package main

import "fmt"

func adder() func(int) int {
	total := 0
	return func(t int) int {
		total += t
		return total
	}
}
func main() {
	pos := adder()
	neg := adder()
	for i := 0; i <= 4; i++ {
		fmt.Println(pos(i), neg(-2*i))
	}
}
