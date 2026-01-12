package applicaton

import (
	"fmt"
	"slices"
	"tahkteh/internal/entity"
)

func (g *gameController) Out(from int) (*gameStatus, error) {
	color := entity.White
	if g.turn == 2 {
		color = entity.Black
	}

	if g.turn == 1 {
		if ok := g.CheckAllHome([]int{0, 1, 2, 3, 4}, entity.White); !ok {
			return nil, fmt.Errorf("[%w] make all of your pieces at home", ErrInvalidRequest)
		}
	} else {
		if ok := g.CheckAllHome([]int{19, 18, 17, 16, 15}, entity.Black); !ok {
			return nil, fmt.Errorf("[%w] make all of your pieces at home", ErrInvalidRequest)
		}
	}

	house := from
	if g.turn == 2 {
		house = 20 - from
	} else {
		house = 1 + from
	}
	index := find(g.moves, house)
	if index == -1 {
		return nil, fmt.Errorf("[%w] you must move according to dice", ErrInvalidRequest)
	}

	if err := g.board.Out(from, color); err != nil {
		return nil, err
	}

	g.moves = append(g.moves[:index], g.moves[index+1:]...)
	if len(g.moves) == 0 {
		g.swithTurn()
	}
	return &gameStatus{
		Turn:  g.turn,
		Board: g.board.Board(),
		Dices: g.moves,
	}, nil
}

// -------------- helper -------------------------
func (g *gameController) CheckAllHome(home []int, color entity.Color) bool {
	board := g.board.Board()
	for i := range board {
		if slices.Contains(home, i) {
			continue
		}
		if len(board[i]) > 0 && board[i][0].Color() == color {
			return false
		}
	}
	return true
}
