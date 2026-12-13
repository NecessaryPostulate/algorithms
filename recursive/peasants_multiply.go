package recursive

func PeasantsMultiply(x, y int) int {
	if x == 0 {
		return 0
	}

	var product = PeasantsMultiply(int(x/2), y*2)

	if x%2 != 0 {
		product = product + y
	}

	return product
}
