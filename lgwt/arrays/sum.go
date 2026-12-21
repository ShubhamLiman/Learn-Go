package arrays

func Sum(number [5]int) int {
	sum := 0
	for _, v := range number {
		sum += v
	}
	return sum
}
