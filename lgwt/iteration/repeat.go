package iteration

import "strings"

const countRepeat = 5

func Repeat(s string) string {
	var repeated strings.Builder

	for i := 0; i < countRepeat; i++ {
		repeated.WriteString(s)
	}
	return repeated.String()
}
