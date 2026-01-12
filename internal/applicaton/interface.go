package applicaton

import (
	"errors"
)

type GameController interface {
	RegisterPlayer(player1, player2 string) (*gameStatus, error)
	Move(from, to int) (*gameStatus, error)
	Out(from int) (*gameStatus, error)
}

var (
	ErrInvalidRequest = errors.New("invalid request")
)
