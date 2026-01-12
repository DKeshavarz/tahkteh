package entity

import "fmt"

type Board struct {
	size   int
	places [][]*Piece
}

// Use builder disghn patter
func NewBoard(size int) (*Board, error) {
	if size <= 0 {
		return nil, fmt.Errorf("[%w], borad size must be positive", ErrInvlidArgument)
	}
	arr := make([][]*Piece, 0, size)
	for range size {
		arr = append(arr, make([]*Piece, 0))
	}
	return &Board{
		size:   size,
		places: arr,
	}, nil
}

func (b *Board) Put(house int, p *Piece) error {
	if !b.validPlace(house) {
		return fmt.Errorf("[%w] this place dosn't exit", ErrInvlidArgument)
	}

	if len(b.places[house]) > 0 {
		if b.places[house][0].color != p.color {
			return fmt.Errorf("[%w] can't stack pieces with different color", ErrInvliadRequest)
		}
	}

	b.places[house] = append(b.places[house], p)
	return nil
}

func (b *Board) Board() [][]*Piece {
	return b.places
}

func (b *Board) Move(from, to int, color Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", ErrInvlidArgument)
	}
	if !b.validPlace(to) {
		return fmt.Errorf("[%w] invalid destination point", ErrInvlidArgument)
	}

	if !color.validate() {
		return fmt.Errorf("[%w] this color dosn't exsit", ErrInvlidArgument)
	}

	stackSize := len(b.places[from])
	if stackSize <= 0 {
		return fmt.Errorf("[%w] destination point is empty", ErrInvliadRequest)
	}

	piece := b.places[from][stackSize-1]
	if piece.color != color {
		return fmt.Errorf("[%w] you can not move this piece", ErrInvliadRequest)
	}
	if err := b.Put(to, piece); err != nil {
		return err
	}
	b.places[from] = b.places[from][:stackSize-1]

	return nil
}

func (b *Board) Out(from int, color Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", ErrInvlidArgument)
	}
	if !color.validate() {
		return fmt.Errorf("[%w] this color dosn't exsit", ErrInvlidArgument)
	}
	stackSize := len(b.places[from])
	if stackSize <= 0 {
		return fmt.Errorf("[%w] destination point is empty", ErrInvliadRequest)
	}
	piece := b.places[from][stackSize-1]
	if piece.color != color {
		return fmt.Errorf("[%w] you can not move this piece", ErrInvliadRequest)
	}

	b.places[from] = b.places[from][:stackSize-1]
	return nil
}

// --------------------------------------------------------
func (b *Board) validPlace(house int) bool {
	return 0 <= house && house < b.size
}
