package applicaton

import (
	"tahkteh/internal/entity"
)

type gameStatus struct {
	Turn  int
	Dices [2]int
	Board [][]*entity.Piece
}

func (g *gameController) RegisterPlayer(player1, player2 string) (response *gameStatus, err error) {
	if g.players[0], err = entity.NewPlayer(player1, entity.White); err != nil {
		return nil, err
	}

	if g.players[1], err = entity.NewPlayer(player2, entity.Black); err != nil {
		return nil, err
	}

	
	dice1 := g.dice.Roll()
	dice2 := g.dice.Roll()
	
	g.lastDices = append(g.lastDices, dice1, dice2)
	if dice1 == dice2 {
		g.lastDices = append(g.lastDices, dice1, dice1)
	}

	return &gameStatus{
		Turn: g.turn,
		Dices: [2]int{dice1, dice2},
		Board: g.board.Board(),
	}, nil
}
