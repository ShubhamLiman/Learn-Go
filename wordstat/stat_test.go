package main

import "testing"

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
