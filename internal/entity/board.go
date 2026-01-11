package entity

import "fmt"

type Board struct {
	size int
	places [][]*Piece
}

func NewBoard(size int)(*Board, error) {
	if size <= 0 {
		return nil, fmt.Errorf("[%w], borad size must be positive", ErrInvlidArgument)
	}
	arr := make([][]*Piece, 0, size)
	for range size {
		arr = append(arr, make([]*Piece, 0))
	}
	return &Board{
		size: size,
		places: arr,
	}, nil
}