package game

import (
	"tahkteh/internal/entity"
)

type GameController interface {
	RegisterPlayer(player1, player2 string) (*GameStatus, error)
	RegisterWithAI(playerName string) (*GameStatus, error)
	Subscribe() <-chan *GameStatus
	Publish(gameStatus *GameStatus)
	CurrentColor() entity.Color
	HaveMove(int) bool

	// New moves
	// Put(piece entity.Piece, place int) error
	// Pick(place int)

	
	// Moves
	Move(from, to int) (*GameStatus, error)
	Out(from int) (*GameStatus, error)
	In(to int) (*GameStatus, error)
}
