package main

import "fmt"

type Resetter interface {
	Reset()
}

type Timer struct{ Sec int }

func (t *Timer) Reset() { t.Sec = 0 }

func main() {
	t := Timer{30}
	var r Resetter
	r = &t
	r.Reset()
	// r = t
	t.Reset()
	fmt.Println(t.Sec)
}
