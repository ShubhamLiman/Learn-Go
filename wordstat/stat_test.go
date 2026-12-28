package main

import (
	"slices"
	"testing"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Stats
	}{
		{"empty", "", Stats{Lines: 0, Words: 0, Chars: 0}},
		{"one word", "hello", Stats{Lines: 0, Words: 1, Chars: 5}},
		{"extra spaces", "  a   b  ", Stats{Lines: 0, Words: 2, Chars: 9}},
		{"two lines", "the cat\nsat\n", Stats{Lines: 2, Words: 3, Chars: 12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. call Count with tt.input and store the result in got
			got := Count(tt.input)
			// 2. if got != tt.want, report it with t.Errorf using %+v for both
			if got != tt.want {
				t.Errorf("wanted %+v but got %+v", tt.want, got)
			}
		})
	}
}

func TestTopWords(t *testing.T) {
	tests := []struct {
		name  string
		input string
		n     int
		want  []WordCount
	}{
		{"empty", "", 5, nil},
		{"top two", "the cat the mat the end", 2, []WordCount{{"the", 3}, {"cat", 1}}},
		{"fewer than n", "b a b a c", 5, []WordCount{{"a", 2}, {"b", 2}, {"c", 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. call TopWords with tt.input and tt.n; store the result in got
			got := TopWords(tt.input, tt.n)
			// 2. if !slices.Equal(got, tt.want), report with t.Errorf using %+v for both
			if !slices.Equal(got, tt.want) {
				t.Errorf("wanted %+v but got %+v", tt.want, got)
			}
		})
	}
}
