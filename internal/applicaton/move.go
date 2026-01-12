package applicaton

import (
	"fmt"
	"tahkteh/internal/entity"
)

func (g *gameController) Move(from, to int) (*gameStatus, error) {
	if from == to {
		return nil, fmt.Errorf("[%w] source and destnation must differ", ErrInvalidRequest)
	}
	//TODO: make this with enem
	if (g.turn == 1 && from < to) || (g.turn == 2 && from > to) {
		return nil, fmt.Errorf("[%w] you must move on opposite way", ErrInvalidRequest)
	}

	color := entity.White
	if g.turn == 2 {
		color = entity.Black
	}

	distance := from - to
	if distance < 0 {
		distance = -distance
	}
	index := find(g.moves, distance)
	if index == -1 {
		return nil, fmt.Errorf("[%w] you must move according to dice", ErrInvalidRequest)
	}
	
	//TODO: unwrap error
	if err := g.board.Move(from, to, color); err != nil {
		return nil, err
	}

	g.moves = append(g.moves[:index], g.moves[index+1:]...)
	if len(g.moves) == 0 {
		g.turn = g.turn % 2 + 1
		num1 := g.dice.Roll()
		num2 := g.dice.Roll()
		g.moves = append(g.moves, num1, num2)
		if num1 == num2 {
			g.moves = append(g.moves, num1, num2)
		}
	}
	return &gameStatus{
		Turn: g.turn,
		Board: g.board.Board(),
		Dices: g.moves,
	}, nil
}

func find(arr []int, targer int) int {
	for i := range arr {
		if arr[i] == targer {
			return i
		}
	}
	return -1
}
