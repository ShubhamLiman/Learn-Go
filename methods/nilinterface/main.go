package main

import "fmt"

type Resetter interface {
	Reset()
}
type Timer struct{ Sec int }

func (t *Timer) Reset() {
	if t == nil {
		fmt.Println("nil timer")
		return
	}
	t.Sec = 0
}
func main() {
	var tp *Timer
	var r Resetter
	r = tp
	fmt.Printf("(%v, %T)\n", r, r)
	fmt.Println(r == nil)
	r.Reset()

	var empty Resetter
	fmt.Printf("(%v, %T)\n", empty, empty)
	fmt.Println(empty == nil)
	empty.Reset()
}
