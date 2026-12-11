package main

import "fmt"

func main() {
	c := make(chan int)
	select {
	case v := <-c:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing redy")
	}
}
