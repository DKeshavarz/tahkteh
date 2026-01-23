package board

import (
	"errors"
	"fmt"
	"slices"
	"tahkteh/internal/entity"
	"tahkteh/pkg/helper"
	"tahkteh/pkg/stderr"
)

type Board struct {
	size      int
	whiteHome []int
	blackHome []int
	places    [][]*entity.Piece

	whiteOuts []*entity.Piece
	blackOuts []*entity.Piece
}

var (
	ErrEmptyHouse = errors.New("this house is empty")
)

func NewBoard(size int, whitehome, blackHome []int) (*Board, error) {
	if size <= 0 {
		return nil, fmt.Errorf("[%w], borad size must be positive", stderr.ErrInvalidArgument)
	}
	arr := make([][]*entity.Piece, 0, size)
	for range size {
		arr = append(arr, make([]*entity.Piece, 0))
	}

	for _, val := range whitehome {
		if !(0 <= val && val < size) {
			return nil, fmt.Errorf("[%w], house should be on board", stderr.ErrInvalidArgument)
		}
	}

	for _, val := range blackHome {
		if !(0 <= val && val < size) {
			return nil, fmt.Errorf("[%w], house should be on board", stderr.ErrInvalidArgument)
		}
	}

	return &Board{
		size:      size,
		places:    arr,
		blackHome: blackHome,
		whiteHome: whitehome,
	}, nil
}

func (b *Board) Equal(a *Board) bool {
	if b.size != a.size {
		return false
	}

	if !helper.IsEqualBoards(a.places, b.places) {
		return false
	}

	if !slices.Equal(a.blackHome, b.blackHome) || !slices.Equal(a.whiteHome, b.whiteHome) {
		return false
	}
	return true
}

// ------------- helpers --------------
func (b *Board) validPlace(house int) bool {
	return 0 <= house && house < b.size
}
