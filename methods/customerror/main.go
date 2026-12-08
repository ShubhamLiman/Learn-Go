package main

import "fmt"

type NegativeError struct {
	Value int
}

func (e *NegativeError) Error() string {
	return fmt.Sprintf("negative number: %v", e.Value)
}

func check(n int) error {
	if n < 0 {
		return &NegativeError{n}
	}
	return nil
}

func main() {
	fmt.Println(check(5))
	fmt.Println(check(-3))
	err := check(-8)
	fmt.Printf("%T\n", err)
}
