package game

import (
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)



func (g *gameController) RegisterPlayer(player1, player2 string) (response *GameStatus, err error) {
	g.players = make([]*entity.Player, 2)
	if g.players[0], err = entity.NewPlayer(player1, entity.White); err != nil {
		return nil, err
	}

	if g.players[1], err = entity.NewPlayer(player2, entity.Black); err != nil {
		return nil, err
	}

	g.rollDices()
	g.usingAgent = false
	return &GameStatus{
		Turn:  g.turn,
		Dices: g.moves,
		Board: g.board.Board(),
	}, nil
}

func (g *gameController) RegisterWithAI(playerName string) (response *GameStatus, err error) {
	g.players = make([]*entity.Player, 1)
	if g.players[0], err = entity.NewPlayer(playerName, entity.White); err != nil {
		return nil, err
	}

	if g.ai == nil {
		return nil, stderr.Internal("You didn't get AI value")
	}
	g.rollDices()
	g.usingAgent = true

	return &GameStatus{
		Turn:  g.turn,
		Dices: g.moves,
		Board: g.board.Board(),
	}, nil
}
