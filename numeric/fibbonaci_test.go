package numeric

import (
	"fmt"
	"testing"
)

func TestFibbonaci(t *testing.T) {
	var expected = [...]int{
		1,
		1,
		2,
		3,
		5,
		8,
		13,
		21,
		34,
		55,
	}

	for k, v := range expected {
		t.Run(fmt.Sprintf("Fibbonaci(%d)", k + 1), func(t *testing.T) {
			var actual = Fibbonaci(k + 1)

			if actual != v {
				t.Errorf("expected %d, got %d", v, actual)
			}
		})
	}
}
