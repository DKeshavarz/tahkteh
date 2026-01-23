package entity

import (
	"fmt"
	"tahkteh/pkg/stderr"
)

type Player struct {
	color Color
	name  string
}

func NewPlayer(name string, color Color) (*Player, error) {
	if !color.Validate() {
		return nil, fmt.Errorf("[%w] invalid color", stderr.ErrInvalidArgument)
	}

	if len(name) > 8 {
		return nil, fmt.Errorf("[%w] long name", stderr.ErrInvalidArgument)
	}
	return &Player{
		name:  name,
		color: color,
	}, nil
}
