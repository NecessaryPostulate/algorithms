package recursive

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Peg uint8
type Disc uint8

const (
	LeftPeg Peg = iota
	MiddlePeg
	RightPeg
)
const PEGS = 3

func Hanoi(n uint8, from Peg, to Peg) error {
	if from == to {
		return errors.New("from and to cannot be the same peg")
	}

	var temp Peg

	switch from {
	case LeftPeg:
		switch to {
		case MiddlePeg:
			temp = RightPeg
		case RightPeg:
			temp = MiddlePeg
		}
	case MiddlePeg:
		switch to {
		case LeftPeg:
			temp = RightPeg
		case RightPeg:
			temp = LeftPeg
		}
	case RightPeg:
		switch to {
		case LeftPeg:
			temp = MiddlePeg
		case MiddlePeg:
			temp = LeftPeg
		}
	}

	var state = newState(n, from)
	drawTowers(state, false)
	hanoi(n, state, from, to, temp)

	return nil
}

func hanoi(n uint8, state [PEGS][]Disc, from, to, temp Peg) {
	if n == 0 {
		return
	}

	hanoi(n-1, state, from, temp, to)
	moveDisc(n, from, to, state)
	drawTowers(state, true)
	hanoi(n-1, state, temp, to, from)
}

func moveDisc(n uint8, from, to Peg, state [PEGS][]Disc) {
	var fromIndex = slices.Index(state[from], Disc(n))
	state[from][fromIndex] = Disc(0)
	var toIndex = slices.Index(state[to], Disc(0))
	state[to][toIndex] = Disc(n)
	slices.Sort(state[to])
}

func newState(n uint8, from Peg) [PEGS][]Disc {
	var state = [PEGS][]Disc{
		make([]Disc, n),
		make([]Disc, n),
		make([]Disc, n),
	}

	for i := range n {
		switch from {
		case LeftPeg:
			state[LeftPeg][i] = Disc(i + 1)
			state[MiddlePeg][i] = Disc(0)
			state[RightPeg][i] = Disc(0)
		case MiddlePeg:
			state[LeftPeg][i] = Disc(0)
			state[MiddlePeg][i] = Disc(i + 1)
			state[RightPeg][i] = Disc(0)
		case RightPeg:
			state[LeftPeg][i] = Disc(0)
			state[MiddlePeg][i] = Disc(0)
			state[RightPeg][i] = Disc(i + 1)
		}
	}

	return state
}

func drawTowers(state [PEGS][]Disc, redraw bool) {
	time.Sleep(time.Millisecond * 333)
	const pegGap = "   "
	height := len(state[0])
	pegWidth := 2*height + 1
	var board strings.Builder
	if redraw {
		fmt.Fprintf(&board, "\x1b[%dA\r", height+2)
	}

	for row := -1; row < height; row++ {
		for peg := range state {
			if peg > 0 {
				board.WriteString(pegGap)
			}

			symbol := "^"
			if row >= 0 {
				disc := int(state[peg][row])
				symbol = "|"
				if disc > 0 {
					symbol = strings.Repeat("=", 2*disc+1)
				}
			}

			padding := strings.Repeat(" ", (pegWidth-len(symbol))/2)
			board.WriteString(padding)
			board.WriteString(symbol)
			board.WriteString(padding)
		}
		board.WriteByte('\n')
	}

	board.WriteString(strings.Repeat("-", PEGS*pegWidth+(PEGS-1)*len(pegGap)))
	board.WriteByte('\n')
	fmt.Print(board.String())
}
