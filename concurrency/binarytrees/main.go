package main

import (
	"fmt"

	"golang.org/x/tour/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	if t == nil {
		return
	}
	Walk(t.Left, ch)
	ch <- t.Value
	Walk(t.Right, ch)
}

func main() {
	ch := make(chan int)
	go Walk(tree.New(1), ch)
	for range 10 {
		fmt.Println(<-ch)
	}

}
