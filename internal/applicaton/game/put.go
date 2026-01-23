package game

import "tahkteh/internal/entity"

func (g *gameController) Put(house int, piece *entity.Piece) error {
	return g.board.Put(house, piece)
}

func (g *gameController) Pick(place int) error {
	return nil
}