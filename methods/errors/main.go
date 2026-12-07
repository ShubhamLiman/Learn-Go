package main

import (
	"fmt"
	"strconv"
)

func main() {
	// n, err := strconv.Atoi("42")
	// fmt.Println(n, err)
	// m, err := strconv.Atoi("4x2")
	// fmt.Println(m, err)

	str := []string{"42", "4x2", "-7"}
	for _, s := range str {
		m, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("bad input:", err)
		} else {
			fmt.Println("got", m)
		}
	}
}
