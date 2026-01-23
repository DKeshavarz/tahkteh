package board

import (
	"fmt"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

func (b *Board) Out(from int, color entity.Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", stderr.ErrInvalidArgument)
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

	b.places[from] = b.places[from][:stackSize-1]
	return nil
}
