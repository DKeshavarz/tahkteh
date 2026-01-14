package board

import "tahkteh/internal/entity"

func (b *Board) WhiteHome() []int {
	return b.whiteHome
}

func (b *Board) BlackHome() []int {
	return b.blackHome
}

func (b *Board) Board() [][]*entity.Piece {
	return b.places
}

func (b *Board) HaveOut(c entity.Color) bool {
	if c == entity.White {
		return len(b.whiteOuts) > 0
	}
	return len(b.blackOuts) > 0
}
