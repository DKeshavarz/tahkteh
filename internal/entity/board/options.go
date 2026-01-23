package board

import (
	"tahkteh/internal/entity"
)

type fn func(b *Board)

func New(ops ...fn) *Board {
	board := &Board{}

	for _, option := range ops {
		option(board)
	}

	return board
}

func WithSize(size int) fn {
	return func(b *Board) {
		b.size = size

		b.places = make([][]*entity.Piece, 0, size)
		for range size {
			b.places = append(b.places, make([]*entity.Piece, 0))
		}
	}
}

func Put(house int, pieces []*entity.Piece) fn {
	return func(b *Board) {
		if !(0 <= house && house < b.size) {
			return
		}

		b.places[house] = append(b.places[house], pieces...)

	}
}
