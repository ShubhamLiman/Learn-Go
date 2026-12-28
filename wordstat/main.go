package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Fprintln(os.Stderr, "usage: wordstat <file>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	counts := Count(string(data))
	fmt.Println("lines:", counts.Lines)
	fmt.Println("words:", counts.Words)
	fmt.Println("chars:", counts.Chars)
	wordCount := TopWords(string(data), 5)
	fmt.Println("top words:")
	for _, v := range wordCount {
		fmt.Printf("  %s %d\n", v.Word, v.Count)
	}
}
