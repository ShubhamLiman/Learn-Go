package main

import "fmt"

type Book struct {
	Title string
	Pages int
}

func (b Book) String() string {
	return fmt.Sprintf("%v (%v pages)", b.Title, b.Pages)
}

func main() {
	b := Book{"Go Basics", 120}
	fmt.Println(b)
	fmt.Printf("[%v]\n", b)
	fmt.Println(b.Pages)
}
