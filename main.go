package main

import (
	"fmt"
	"necessarypostulate/algorithms/recursive"
)

func main() {
	var err = recursive.Hanoi(64, recursive.MiddlePeg, recursive.LeftPeg)

	if err != nil {
		fmt.Println(err.Error())
	}
}
