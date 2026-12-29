package main

import (
	"bytes"
	"testing"
)

func TestGreet(t *testing.T) {
	buffer := bytes.Buffer{}
	Greet(&buffer, "Chris")
	want := "Hello, Chris"
	got := buffer.String()
	if got != want {
		t.Errorf("got: %q but wanted %q", got, want)
	}
}
