package main

import "fmt"

type Shape interface {
	Area() int
}

type Rect struct{ W, H int }
type Square struct{ Side int }

func (r Rect) Area() int { return r.W * r.H }

func (s Square) Area() int { return s.Side * s.Side }

func main() {
	var s Shape
	s = Rect{3, 4}
	fmt.Printf("(%v, %T)\n", s, s)
	fmt.Println(s.Area())
	s = Square{5}
	fmt.Printf("(%v, %T)\n", s, s)
	fmt.Println(s.Area())
}
