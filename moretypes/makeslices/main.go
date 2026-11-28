package main

import "fmt"

func main() {
	var empty []int
	fmt.Println(empty, len(empty), cap(empty))
	fmt.Println(empty == nil)

	scores := make([]int, 3, 10)
	fmt.Println(len(scores), cap(scores), scores)
	scores[2] = 7
	scores = scores[:5]
	fmt.Println(len(scores), cap(scores), scores)
	scores = scores[2:]
	fmt.Println(len(scores), cap(scores), scores)
}
