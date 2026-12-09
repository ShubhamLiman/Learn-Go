package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func (rot rot13Reader) Read(b []byte) (n int, err error) {
	n, err = rot.r.Read(b)
	for i := 0; i < n; i++ {
		b[i] = rot13(b[i])
	}
	return n, err
}

func rot13(c byte) byte {
	if c >= 'A' && c <= 'M' {
		return c + 13
	} else if c >= 'N' && c <= 'Z' {
		return c - 13
	} else if c >= 'a' && c <= 'm' {
		return c + 13
	} else if c >= 'n' && c <= 'z' {
		return c - 13
	} else {
		return c
	}
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}
	io.Copy(os.Stdout, &r)
}
