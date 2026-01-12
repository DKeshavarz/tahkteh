package applicaton

import (
	"log"
	"tahkteh/internal/entity"
)

type gameController struct {
	turn    int
	players [2]*entity.Player
	board   *entity.Board
	dice    *entity.Dice
	moves   []int
}

func New() GameController {
	dice, err := entity.NewDice(1, 6)
	if err != nil {
		log.Fatal(err)
	}
	return &gameController{
		turn:  1,
		dice:  dice,
		board: defaultBoard(),
	}
}

// ------------- helper --------------------
func defaultBoard() *entity.Board {
	board, err := entity.NewBoard(20)
	if err != nil {
		log.Fatal(err)
	}

	order := map[int]struct {
		count int
		color entity.Color
	}{
		0:  {2, entity.Black},
		4:  {5, entity.White},
		6:  {3, entity.White},
		9:  {5, entity.Black},
		10: {5, entity.White},
		13: {3, entity.Black},
		15: {5, entity.Black},
		19: {2, entity.White},
	}

	for key, value := range order {
		for range value.count {
			p, err := entity.NewPiece(value.color)
			if err != nil {
				log.Fatal(err)
			}
			if err := board.Put(key, p); err != nil {
				log.Fatal(err)
			}
		}
	}
	return board
}

func (g *gameController) swithTurn() {
	g.turn = g.turn%2 + 1
	g.rollDices()
}

func (g *gameController) rollDices() {
	num1 := g.dice.Roll()
	num2 := g.dice.Roll()

	g.moves = nil
	g.moves = append(g.moves, num1, num2)
	if num1 == num2 {
		g.moves = append(g.moves, num1, num2)
	}
}