package arrays

func Sum(number []int) int {
	sum := 0
	for _, v := range number {
		sum += v
	}
	return sum
}

func SumAll(numbersToSum ...[]int) []int {

	var sums []int
	for _, v := range numbersToSum {
		sums = append(sums, Sum(v))
	}
	return sums
}

func SumAllTails(numbersToSum ...[]int) []int {
	var sums []int
	for _, v := range numbersToSum {
		if len(v) == 0 {
			sums = append(sums, 0)
		} else {
			sums = append(sums, Sum(v[1:]))
		}
	}
	return sums
}
