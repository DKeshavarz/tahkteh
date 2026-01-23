package entity

import (
	"fmt"
	"math/rand"
	"tahkteh/pkg/stderr"
)

type Dice struct {
	high int
	low  int
}

func NewDice(low, high int) (*Dice, error) {
	if low > high {
		return nil, fmt.Errorf("[%w]: invalid low and high", stderr.ErrInvalidArgument)
	}
	if low < 0 {
		return nil, fmt.Errorf("[%w] : dice can input negetive number", stderr.ErrInvalidArgument)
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
