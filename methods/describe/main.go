package main

import "fmt"

func describe(v any) {
	if a, ok := v.(int); ok {
		fmt.Println("int:", a)
	} else if b, ok := v.(string); ok {
		fmt.Println("string:", b)
	} else {
		fmt.Println("something else")
	}
}

func main() {
	describe(7)
	describe("go")
	describe(3.5)
}
