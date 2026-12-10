package main

import (
	"fmt"
	"time"
)

func greet(c chan string) {
	time.Sleep(100 * time.Millisecond)
	c <- "hi from goroutine"
}

func main() {
	c := make(chan string)
	go greet(c)
	msg := <-c
	fmt.Println(msg)
}
