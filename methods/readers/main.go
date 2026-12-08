package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("Hello, Reader!")
	b := make([]byte, 5)
	for {
		n, err := r.Read(b)
		fmt.Printf("n = %v err = %v %q\n", n, err, b[:n])
		// fmt.Printf("n = %v err = %v %q\n", n, err, b)
		if err == io.EOF {
			break
		}
	}
}
