package main

import "fmt"

func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

func Count[T comparable](s []T, v T) int {
	count := 0
	for _, val := range s {
		if val == v {
			count++
		}
	}
	return count
}

func main() {
	si := []int{10, 20, 15, -10}
	fmt.Println(Index(si, 15))

	ss := []string{"foo", "bar", "baz"}
	fmt.Println(Index(ss, "hello"))

	fmt.Println(Count([]int{1, 2, 1, 3, 1}, 1))
	fmt.Println(Count([]string{"go", "rust", "go"}, "python"))
}
