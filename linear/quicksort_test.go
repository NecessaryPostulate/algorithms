package linear

import (
	"testing"
)

func TestQuickSort(t *testing.T) {
	var expected = [...]int{
		0,
		1,
		2,
		3,
		4,
		5,
		6,
		7,
		8,
		9,
		10,
		11,
		12,
	}
	var input = []int{
		12,
		11,
		10,
		9,
		8,
		7,
		6,
		5,
		4,
		3,
		2,
		1,
		0,
	}

	t.Run("QuickSort", func(t *testing.T) {
		QuickSort(input)

		if len(input) != len(expected) {
			t.Error("input and expected have different lengths")
		}

		for i := range input {
			if input[i] != expected[i] {
				t.Errorf("at input[%d] expected %d, got %d", i, expected[i], input[i])
			}
		}
	})
}
