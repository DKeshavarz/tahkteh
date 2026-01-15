package board

import (
	"fmt"
	"tahkteh/internal/entity"
)



func (b *Board) In(to int, c entity.Color) error {
	if !b.validPlace(to) {
		return fmt.Errorf("[%w] the house dosen't exsit", entity.ErrInvlidArgument)
	}

	if !c.Validate() {
		return fmt.Errorf("[%w] this color doen't exist", entity.ErrInvlidArgument)
	}

	if !b.HaveOut(c) {
		return fmt.Errorf("[%w] there is no pieces out", entity.ErrInvliadRequest)
	}

	var piece *entity.Piece
	if c == entity.Black {
		piece = b.blackOuts[0]
		b.blackOuts = b.blackOuts[1:]
	} else {
		piece = b.whiteOuts[0]
		b.whiteOuts = b.whiteOuts[1:]
	}
	return b.Put(to, piece)
}