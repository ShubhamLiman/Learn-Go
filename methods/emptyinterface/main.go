package main

import "fmt"

type Rect struct {
	W, H int
}

func main() {
	var x interface{}
	fmt.Printf("(%v, %T)\n", x, x)
	x = 42
	fmt.Printf("(%v, %T)\n", x, x)
	x = "hello"
	fmt.Printf("(%v, %T)\n", x, x)
	x = Rect{3, 4}
	fmt.Printf("(%v, %T)\n", x, x)
}
