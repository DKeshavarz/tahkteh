package board

import (
	"fmt"
	"tahkteh/internal/entity"
)

type Board struct {
	size      int
	whiteHome []int
	blackHome []int
	places    [][]*entity.Piece

	whiteOuts []*entity.Piece
	blackOuts []*entity.Piece
}

// Use builder disghn patter
func NewBoard(size int, whitehome, blackHome []int) (*Board, error) {
	if size <= 0 {
		return nil, fmt.Errorf("[%w], borad size must be positive", entity.ErrInvlidArgument)
	}
	arr := make([][]*entity.Piece, 0, size)
	for range size {
		arr = append(arr, make([]*entity.Piece, 0))
	}

	for _, val := range whitehome {
		if !(0 <= val && val < size) {
			return nil, fmt.Errorf("[%w], house should be on board", entity.ErrInvlidArgument)
		}
	}

	for _, val := range blackHome {
		if !(0 <= val && val < size) {
			return nil, fmt.Errorf("[%w], house should be on board", entity.ErrInvlidArgument)
		}
	}

	return &Board{
		size:   size,
		places: arr,
		blackHome: blackHome,
		whiteHome: whitehome,
	}, nil
}

// ------------- helpers --------------
func (b *Board) validPlace(house int) bool {
	return 0 <= house && house < b.size
}
