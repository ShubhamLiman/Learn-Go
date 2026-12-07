package main

import "fmt"

// func describe(v any) {
// 	if a, ok := v.(int); ok {
// 		fmt.Println("int:", a)
// 	} else if b, ok := v.(string); ok {
// 		fmt.Println("string:", b)
// 	} else {
// 		fmt.Println("something else")
// 	}
// }

func describe(v any) {
	switch x := v.(type) {
	case int:
		fmt.Println("int:", x)
	case string:
		fmt.Println("string:", x)
	case bool:
		fmt.Println("bool:", x)
	default:
		fmt.Printf("something else: %T\n", x)
	}
}

func main() {
	describe(7)
	describe("go")
	describe(3.5)
	describe(true)
}
