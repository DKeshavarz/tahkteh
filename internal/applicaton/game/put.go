package game

import (
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

func (g *gameController) Put(house int, piece *entity.Piece) error {
	if piece.Color() != g.CurrentColor() {
		return stderr.InvalidReq("you can only move your color")
	}

	var stack []*entity.Piece
	for range 2 {
		if piece, err := g.board.Pick(house); err == nil {
			stack = append(stack, piece)
		}
	}

	if len(stack) > 0 {
		if stack[0].Color() != piece.Color() {
			if len(stack) == 1 {
				g.outs = append(g.outs, stack[0])
				stack = nil
			} else {
				return stderr.InvalidReq("you can not put your piece in opponent stack")
			}
		}
	}

	for i := range stack {
		g.board.Put(house, stack[i])
	}

	return g.board.Put(house, piece)
}

func (g *gameController) Pick(house int) (*entity.Piece, error) {
	piece, err := g.board.Pick(house)
	if err != nil {
		return nil, err
	}

	if piece.Color() != g.CurrentColor() {
		g.board.Put(house, piece)
		return nil, stderr.InvalidReq("you can only move your color")
	}

	return piece, nil
}
