package entity

import (
	"errors"
	"fmt"
	"math/rand"
)

type Dice struct {
	high int
	low  int
}

var (
	ErrInvlidArgument = errors.New("invalid argument")
	ErrInvliadRequest = errors.New("invalid request")
)

func NewDice(low, high int) (*Dice, error) {
	if low > high {
		return nil, fmt.Errorf("[%w]: invalid low and high", ErrInvlidArgument)
	}
	if low < 0 {
		return nil, fmt.Errorf("[%w] : dice can input negetive number", ErrInvlidArgument)
	}
	return &Dice{
		high: high,
		low:  low,
	}, nil
}

func (d *Dice) Roll() int {
	size := d.high - d.low + 1
	num := rand.Int()%size + d.low
	return num
}
