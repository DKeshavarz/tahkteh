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


func (b *Board)Put(house int, p *Piece) (error) {
	if !b.validPlace(house) {
		return fmt.Errorf("[%w] this place dosn't exit", ErrInvlidArgument)
	}
	
		if len(b.places[house]) > 0 {
		if b.places[house][0].color != p.color {
			return ErrInvliadRequest
		}
	}

	b.places[house] = append(b.places[house], p)
	return nil
}

func (b *Board)Board() [][]*Piece {
	return b.places
}

// --------------------------------------------------------
func (b *Board)validPlace(house int) bool {
	return 0 <=  house && house < b.size 
}
