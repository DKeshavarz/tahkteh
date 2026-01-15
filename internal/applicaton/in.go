package applicaton

import (
	"fmt"
	"slices"
	"tahkteh/internal/entity"
)

func (g *gameController) In(to int) (*GameStatus, error) {
	if g.turn == 2 {
		if !slices.Contains(g.board.WhiteHome(), to) {
			return nil, fmt.Errorf("[%w] you must go sit opponent home", ErrInvalidRequest)
		}
	} else {
		if !slices.Contains(g.board.BlackHome(), to) {
			return nil, fmt.Errorf("[%w] you must go sit on opponent home", ErrInvalidRequest)
		}
	}

	house := to
	if g.turn == 1 {
		house = len(g.board.Board()) - to
	} else {
		house = 1 + to
	}

	index := find(g.moves, house)
	if index == -1 {
		return nil, fmt.Errorf("[%w] you must move according to dice", ErrInvalidRequest)
	}

	color := entity.Black
	if g.turn == 1 {
		color = entity.White
	}
	if err :=g.board.In(to, color); err != nil {
		return nil, err
	}

	g.moves = append(g.moves[:index], g.moves[index+1:]...)
	
	if len(g.moves) == 0 {
		g.swithTurn()
	}
	return &GameStatus{
		Turn: g.turn,
		Dices: g.moves,
		Board: g.board.Board(),
	}, nil
}
