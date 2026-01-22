package game

import (
	"errors"
	"tahkteh/internal/entity"
)

type GameController interface {
	RegisterPlayer(player1, player2 string) (*GameStatus, error)
	RegisterWithAI(playerName string) (*GameStatus, error)
	Subscribe() <-chan *GameStatus
	CurrentColor() entity.Color
	HaveMove(int) bool

	// Moves
	Move(from, to int) (*GameStatus, error)
	Out(from int) (*GameStatus, error)
	In(to int) (*GameStatus, error)
}

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrInternal       = errors.New("interanll error")
)
