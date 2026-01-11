package entity

import "fmt"

type Piece struct {
	color Color
}

func NewPiece(c Color) (*Piece, error){
	if c != Black && c != White {
		return nil, fmt.Errorf("[%w] invliad color", ErrInvlidArgument)
	}
	return &Piece{
		color: c,
	}, nil
}