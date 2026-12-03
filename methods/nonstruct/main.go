package main

import "fmt"

type Score int

func (s Score) Double() Score {
	return s * 2
}

func main() {
	s := Score(21)
	fmt.Println(s.Double())
}
