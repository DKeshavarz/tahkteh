package game

import (
	"errors"
)

type GameController interface {
	RegisterPlayer(player1, player2 string) (*GameStatus, error)
	RegisterWithAI(playerName string) (*GameStatus, error)
	Move(from, to int) (*GameStatus, error)
	Out(from int) (*GameStatus, error)
	In(to int) (*GameStatus, error)
	Subscribe() <-chan *GameStatus
}

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrInternal       = errors.New("interanll error")
)
