package main

import (
	"fmt"
	"math"
)

type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string {
	return fmt.Sprintf("cannot Sqrt negative number: %v", float64(e))
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(Sqrt(-2))
}

func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, ErrNegativeSqrt(x)
	} else {
		z := 1.0
		var prev float64
		steps := 0
		for i := 0; i < 10; i++ {
			prev = z
			z -= (z*z - x) / (2 * z)
			steps++
			if math.Abs(z-prev) < 1e-10 {
				break
			}

		}
		return z, nil
	}

}

// func squrt(num float64) float64 {
// 	z := 1.0
// 	var prev float64
// 	steps := 0
// 	for i := 0; i < 10; i++ {
// 		prev = z
// 		z -= (z*z - num) / (2 * z)
// 		steps++
// 		if math.Abs(z-prev) < 1e-10 {
// 			break
// 		}

// 	}
// 	return z
// }
