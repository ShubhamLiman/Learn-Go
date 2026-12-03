package main

import "fmt"

type Light struct {
	On         bool
	Brightness int
}

func (l *Light) Toggle() {
	l.On = !l.On
}

func (l *Light) Dim(by int) {
	if l.Brightness-by >= 0 {
		l.Brightness -= by
	} else {
		l.Brightness = 0
	}
}

func (l *Light) Status() {
	fmt.Println(l.On, l.Brightness)
}

func main() {
	l := Light{false, 50}
	l.Toggle()
	l.Dim(20)
	l.Status()
	l.Dim(100)
	l.Status()
}
