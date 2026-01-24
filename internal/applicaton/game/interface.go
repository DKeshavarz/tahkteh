package game

import (
	"tahkteh/internal/entity"
)

type GameController interface {
	//TODO Remobe this function and use them as constectore 
	RegisterPlayer(player1, player2 string) (*GameStatus, error)
	RegisterWithAI(playerName string) (*GameStatus, error)


	CurrentColor() entity.Color
	HaveMove(num int) bool
	ConsumeMove(num int)

	// comunication
	Subscribe() <-chan *GameStatus
	Publish(gameStatus *GameStatus)

	// New moves
	Put(place int, piece *entity.Piece) error
	Pick(place int) (*entity.Piece, error)
	HaveOut() bool
	BringOut(house int) error
	
	// Moves
	Move(from, to int) (*GameStatus, error)
	Out(from int) (*GameStatus, error)
	In(to int) (*GameStatus, error)
}
