package main

import "fmt"

func squares(n int, c chan int) {
	for i := 1; i <= n; i++ {
		c <- i * i
	}
	close(c)
}

func main() {
	c := make(chan int)
	go squares(5, c)
	total := 0
	for i := range c {
		total += i
	}
	fmt.Println(total)
}
