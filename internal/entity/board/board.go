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
			return nil, fmt.Errorf("[%w], bhose should be on board", entity.ErrInvlidArgument)
		}
	}

	for _, val := range blackHome {
		if !(0 <= val && val < size) {
			return nil, fmt.Errorf("[%w], bhose should be on board", entity.ErrInvlidArgument)
		}
	}

	return &Board{
		size:   size,
		places: arr,
		blackHome: blackHome,
		whiteHome: whitehome,
	}, nil
}

func (b *Board) Put(house int, p *entity.Piece) error {
	if !b.validPlace(house) {
		return fmt.Errorf("[%w] this place dosn't exit", entity.ErrInvlidArgument)
	}

	if len(b.places[house]) > 0 {
		if b.places[house][0].Color() != p.Color() {
			if len(b.places[house]) != 1 {
				return fmt.Errorf("[%w] can't stack pieces with different color", entity.ErrInvliadRequest)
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

func (b *Board) Board() [][]*entity.Piece {
	return b.places
}

func (b *Board) Move(from, to int, color entity.Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", entity.ErrInvlidArgument)
	}
	if !b.validPlace(to) {
		return fmt.Errorf("[%w] invalid destination point", entity.ErrInvlidArgument)
	}

	if !color.Validate() {
		return fmt.Errorf("[%w] this color dosn't exsit", entity.ErrInvlidArgument)
	}

	stackSize := len(b.places[from])
	if stackSize <= 0 {
		return fmt.Errorf("[%w] destination point is empty", entity.ErrInvliadRequest)
	}

	piece := b.places[from][stackSize-1]
	if piece.Color() != color {
		return fmt.Errorf("[%w] you can not move this piece", entity.ErrInvliadRequest)
	}
	if err := b.Put(to, piece); err != nil {
		return err
	}
	b.places[from] = b.places[from][:stackSize-1]

	return nil
}

func (b *Board) Out(from int, color entity.Color) error {
	if !b.validPlace(from) {
		return fmt.Errorf("[%w] invalid source point", entity.ErrInvlidArgument)
	}
	if !color.Validate() {
		return fmt.Errorf("[%w] this color dosn't exsit", entity.ErrInvlidArgument)
	}
	stackSize := len(b.places[from])
	if stackSize <= 0 {
		return fmt.Errorf("[%w] destination point is empty", entity.ErrInvliadRequest)
	}
	piece := b.places[from][stackSize-1]
	if piece.Color() != color {
		return fmt.Errorf("[%w] you can not move this piece", entity.ErrInvliadRequest)
	}

	b.places[from] = b.places[from][:stackSize-1]
	return nil
}

func (b *Board) WhiteHome() []int {
	return b.whiteHome
}

func (b *Board) BlackHome() []int {
	return b.blackHome
}

func (b *Board) HaveOut(c entity.Color) bool {
	if c == entity.White{
		return len(b.whiteOuts) > 0
	}
	return len(b.blackOuts) > 0
}

// --------------------------------------------------------
func (b *Board) validPlace(house int) bool {
	return 0 <= house && house < b.size
}
