package board

import (
	"fmt"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

func (b *Board) Move(from, to int, color entity.Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", stderr.ErrInvalidArgument)
	}
	if !b.validPlace(to) {
		return fmt.Errorf("[%w] invalid destination point", stderr.ErrInvalidArgument)
	}

	if !color.Validate() {
		return fmt.Errorf("[%w] this color dosn't exsit", stderr.ErrInvalidArgument)
	}

	stackSize := len(b.places[from])
	if stackSize <= 0 {
		return fmt.Errorf("[%w] destination point is empty", stderr.ErrInvalidRequest)
	}

	piece := b.places[from][stackSize-1]
	if piece.Color() != color {
		return fmt.Errorf("[%w] you can not move this piece", stderr.ErrInvalidRequest)
	}
	if err := b.Put(to, piece); err != nil {
		return err
	}
	b.places[from] = b.places[from][:stackSize-1]

	return nil
}
