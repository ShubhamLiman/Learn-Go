package main

import (
	"sort"
	"strings"
	"unicode/utf8"
)

type Stats struct {
	Lines, Words, Chars int
}

type WordCount struct {
	Word  string
	Count int
}

func Count(text string) Stats {
	s := Stats{}
	s.Lines = strings.Count(text, "\n")
	s.Words = len(strings.Fields(text))
	s.Chars = utf8.RuneCountInString(text)

	return s
}

func TopWords(text string, n int) []WordCount {
	m := make(map[string]int)
	words := strings.Fields(text)

	for _, v := range words {
		m[v]++
	}
	wc := []WordCount{}
	for w, c := range m {
		wc = append(wc, WordCount{w, c})
	}

	sort.Slice(wc, func(i, j int) bool {
		if wc[i].Count != wc[j].Count {
			return wc[i].Count > wc[j].Count // counts differ: the bigger count goes first
		}
		return wc[i].Word < wc[j].Word // counts are equal: alphabetical order
	})

	if len(wc) > n {
		wc = wc[:n]
	}

	return wc
}
