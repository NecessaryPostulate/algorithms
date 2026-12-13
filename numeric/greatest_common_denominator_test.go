package numeric

import (
	"fmt"
	"testing"
)

func TestGreatestCommonDenominator(t *testing.T) {
	var expected = [...][3]int{
		{18, 30, 6},
		{30, 18, 6},
		{-30, -18, 6},
		{30, -18, 6},
		{-30, 18, 6},
	}

	for _, v := range expected {
		t.Run(fmt.Sprintf("GreatestCommonDenominator(%d, %d)", v[0], v[1]), func(t *testing.T) {
			var actual = GreatestCommonDenominator(v[0], v[1])

			if actual != v[2] {
				t.Errorf("expected %d, got %d", v[2], actual)
			}
		})
	}
}
