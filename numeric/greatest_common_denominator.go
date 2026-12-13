package numeric

import "math"

func GreatestCommonDenominator(a int, b int) int {
	a = int(math.Abs(float64(a)))
	b = int(math.Abs(float64(b)))
	var c = 0

	for {
		c = a % b

		if c == 0 {
			break
		}

		a = b
		b = c
	}

	return b
}
