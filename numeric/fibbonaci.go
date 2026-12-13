package numeric

func Fibbonaci(n int) int {
	var a = 1
	var b = 1

	for k := 3; k <= n; k++ {
		b = a + b // last number in the sequence
		a = b - a // second to last number
	}

	return b
}
