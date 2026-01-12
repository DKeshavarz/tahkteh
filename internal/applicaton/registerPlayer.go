package applicaton

import (
	"tahkteh/internal/entity"
)

type gameStatus struct {
	Turn  int
	Dices []int
	Board [][]*entity.Piece
}

func (g *gameController) RegisterPlayer(player1, player2 string) (response *gameStatus, err error) {
	if g.players[0], err = entity.NewPlayer(player1, entity.White); err != nil {
		return nil, err
	}

	if g.players[1], err = entity.NewPlayer(player2, entity.Black); err != nil {
		return nil, err
	}
	
	g.rollDices()

	return &gameStatus{
		Turn: g.turn,
		Dices: g.moves,
		Board: g.board.Board(),
	}, nil
}
