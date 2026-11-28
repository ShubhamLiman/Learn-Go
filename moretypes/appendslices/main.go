package main

import "fmt"

func main() {
	var evens []int
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			evens = append(evens, i)
		}
	}
	fmt.Println(evens, len(evens))
}
