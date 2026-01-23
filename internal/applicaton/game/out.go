package game

import (
	"fmt"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

func (g *gameController) Out(from int) (*GameStatus, error) {
	color := entity.White
	if g.turn == 2 {
		color = entity.Black
	}

	if g.turn == 1 {
		if ok := g.checkAllHome(g.board.WhiteHome(), entity.White); !ok {
			return nil, fmt.Errorf("[%w] make all of your pieces at home", stderr.ErrInvalidRequest)
		}
	} else {
		if ok := g.checkAllHome(g.board.BlackHome(), entity.Black); !ok {
			return nil, fmt.Errorf("[%w] make all of your pieces at home", stderr.ErrInvalidRequest)
		}
	}

	house := from
	if g.turn == 2 {
		house = 20 - from
	} else {
		house = 1 + from
	}
	index := find(g.moves, house)
	if index == -1 {
		return nil, fmt.Errorf("[%w] you must move according to dice", stderr.ErrInvalidRequest)
	}

	if err := g.board.Out(from, color); err != nil {
		return nil, err
	}

	g.moves = append(g.moves[:index], g.moves[index+1:]...)
	if len(g.moves) == 0 {
		g.swithTurn()
	}
	return &GameStatus{
		Turn:  g.turn,
		Board: g.board.Board(),
		Dices: g.moves,
	}, nil
}

// TODO
// func (g *gameController) Out2(from int) (*GameStatus, error) {
// 	color := g.turnColor()

// 	if err := g.ensureAllPiecesAtHome(color); err != nil {
// 		return nil, err
// 	}

// 	house := g.outHouse(from)
// 	moveIdx := find(g.moves, house)
// 	if moveIdx == -1 {
// 		return nil, fmt.Errorf("[%w] you must move according to dice", stderr.ErrInvalidRequest)
// 	}

// 	if err := g.board.Out(from, color); err != nil {
// 		return nil, err
// 	}

// 	g.consumeMoveAt(moveIdx)

// 	if len(g.moves) == 0 {
// 		g.swithTurn()
// 	}

// 	return g.status(), nil
// }

// func (g *gameController) turnColor() entity.Color {
// 	if g.turn == 2 {
// 		return entity.Black
// 	}
// 	return entity.White
// }

// func (g *gameController) ensureAllPiecesAtHome(color entity.Color) error {
// 	var (
// 		home []int // یا هر نوعی که WhiteHome/BlackHome برمی‌گردونه
// 	)

// 	switch color {
// 	case entity.White:
// 		home = g.board.WhiteHome()
// 	case entity.Black:
// 		home = g.board.BlackHome()
// 	default:
// 		return fmt.Errorf("[%w] invalid color", stderr.ErrInvalidRequest)
// 	}

// 	if ok := g.checkAllHome(home, color); !ok {
// 		return fmt.Errorf("[%w] make all of your pieces at home", stderr.ErrInvalidRequest)
// 	}
// 	return nil
// }

// func (g *gameController) outHouse(from int) int {
// 	if g.turn == 2 {
// 		return 20 - from
// 	}
// 	return 1 + from
// }

// func (g *gameController) consumeMoveAt(i int) {
// 	// safe because i is checked before calling
// 	g.moves = append(g.moves[:i], g.moves[i+1:]...)
// }

// func (g *gameController) status() *GameStatus {
// 	return &GameStatus{
// 		Turn:  g.turn,
// 		Board: g.board.Board(),
// 		Dices: g.moves,
// 	}
// }
