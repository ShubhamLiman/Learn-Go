package main

import "fmt"

func main() {
	temps := []int{21, 25, 19, 30}
	for i, v := range temps {
		fmt.Printf("day %d: %d\n", i, v)
	}
	for i := range temps {
		temps[i] = temps[i] + 1
	}
	total := 0
	for _, v := range temps {
		total += v
	}
	fmt.Println("total:", total)
	fmt.Println(temps)
}
