package game

import (
	"fmt"
	"tahkteh/pkg/helper"
	"tahkteh/pkg/stderr"
)

func (g *gameController) Move(from, to int) (*GameStatus, error) {
	if (g.turn == 1 && from < to) || (g.turn == 2 && from > to) {
		return nil, fmt.Errorf("[%w] you must move on opposite way", stderr.ErrInvalidRequest)
	}

	color := g.CurrentColor()

	if exist := g.board.HaveOut(color); exist {
		return nil, fmt.Errorf("[%w] first put you piece in", stderr.ErrInvalidRequest)
	}

	distance := helper.Abs(from - to)

	index := find(g.moves, distance)
	if index == -1 {
		return nil, fmt.Errorf("[%w] you must move according to dice", stderr.ErrInvalidRequest)
	}

	if err := g.board.Move(from, to, color); err != nil {
		return nil, err
	}

	g.moves = append(g.moves[:index], g.moves[index+1:]...)
	if len(g.moves) == 0 {
		g.swithTurn()
	}
	return g.status(), nil
}

func find(arr []int, targer int) int {
	for i := range arr {
		if arr[i] == targer {
			return i
		}
	}
	return -1
}
