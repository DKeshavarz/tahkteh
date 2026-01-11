package entity

import "fmt"

type Color string

var (
	Black Color= "black"
	White Color= "white"
)

type Player struct {
	color Color
	name string
}

func NewPlayer(name string, color Color) (*Player, error){
	if color != Black && color != White {
		return nil, fmt.Errorf("[%w] invalid color", ErrInvlidArgument)
	}

	if len(name) > 8 {
		return nil, fmt.Errorf("[%w] long name", ErrInvlidArgument)
	}
	return &Player{
		name: name,
		color: color,
	}, nil
}
