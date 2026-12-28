package main

import (
	"strings"
	"unicode/utf8"
)

type Stats struct {
	Lines, Words, Chars int
}

func Count(text string) Stats {
	s := Stats{}
	s.Lines = strings.Count(text, "\n")
	s.Words = len(strings.Fields(text))
	s.Chars = utf8.RuneCountInString(text)

	return s
}
