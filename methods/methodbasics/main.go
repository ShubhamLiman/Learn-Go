package main

import "fmt"

type Rect struct {
	Width, Height int
}

func (r Rect) Area() int {
	return r.Width * r.Height
}

func rectArea(r Rect) int {
	return r.Width * r.Height
}
func main() {
	r := Rect{3, 4}
	fmt.Println(r.Area())
	fmt.Println(Rect{5, 2}.Area())
	q := Rect{6, 7}
	fmt.Println(q.Area(), rectArea(q))
}
