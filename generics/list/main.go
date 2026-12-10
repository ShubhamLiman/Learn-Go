package main

import "fmt"

type List[T any] struct {
	next *List[T]
	val  T
}

func (l *List[T]) Print() {
	temp := l
	// for {

	// 	if temp == nil {
	// 		break
	// 	} else {
	// 		fmt.Println(temp.val)
	// 		temp = temp.next
	// 	}

	// }
	for temp != nil {
		fmt.Println(temp.val)
		temp = temp.next
	}
}
func main() {
	c := &List[int]{val: 30}
	b := &List[int]{val: 20, next: c}
	a := &List[int]{val: 10, next: b}
	a.Print()

	var empty *List[int]
	empty.Print()
}
