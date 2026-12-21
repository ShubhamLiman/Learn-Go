package iteration

const countRepeat = 5

func Repeat(s string) string {
	var repeated string

	for i := 0; i < countRepeat; i++ {
		repeated += s
	}
	return repeated
}
