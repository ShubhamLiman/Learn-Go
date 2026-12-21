package iteration

import "strings"

func Repeat(s string, countRepeat int) string {
	var repeated strings.Builder

	for i := 0; i < countRepeat; i++ {
		repeated.WriteString(s)
	}
	return repeated.String()
}
