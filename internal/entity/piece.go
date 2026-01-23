package entity

import (
	"fmt"
	"tahkteh/pkg/stderr"
)

type Piece struct {
	color Color
}

func NewPiece(c Color) (*Piece, error) {
	if !c.Validate() {
		return nil, fmt.Errorf("[%w] invliad color", stderr.ErrInvalidArgument)
	}
	return &Piece{
		color: c,
	}, nil
}

func (p *Piece) Color() Color {
	return p.color
}
