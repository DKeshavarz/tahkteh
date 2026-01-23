package board

import (
	"fmt"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

func (b *Board) Put(house int, p *entity.Piece) error {
	if !b.validPlace(house) {
		return fmt.Errorf("[%w] this place dosn't exit", stderr.ErrInvalidArgument)
	}

	if len(b.places[house]) > 0 {
		if b.places[house][0].Color() != p.Color() {
			if len(b.places[house]) != 1 {
				return fmt.Errorf("[%w] can't stack pieces with different color", stderr.ErrInvalidRequest)
			} else {
				removePiece := b.places[house][0]
				b.places[house] = nil

				if removePiece.Color() == entity.Black {
					b.blackOuts = append(b.blackOuts, removePiece)
				} else {
					b.whiteOuts = append(b.whiteOuts, removePiece)
				}
			}
		}
	}

	b.places[house] = append(b.places[house], p)
	return nil
}

func (b *Board) Pick(house int) (*entity.Piece, error) {
	if !b.validPlace(house) {
		return nil, stderr.InvalidArg("this house dosn't exist")
	}

	size := len(b.places[house])
	if size == 0 {
		return nil, stderr.New(stderr.ErrInvalidRequest, ErrEmptyHouse)
	}

	top := b.places[house][size-1]
	b.places[house] = b.places[house][:size-1]
	return top, nil
}
