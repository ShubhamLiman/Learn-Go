package main

import (
	"fmt"
	"sync"
	"time"
)

func inc(c *int, mu *sync.Mutex) {
	mu.Lock()
	*c++
	mu.Unlock()
}

func main() {
	var mu sync.Mutex

	count := 0
	for range 1000 {

		go inc(&count, &mu)

	}
	time.Sleep(time.Second)
	fmt.Println(count)
}
