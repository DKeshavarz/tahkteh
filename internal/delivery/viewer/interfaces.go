package viewer

import "tahkteh/internal/entity"

type Board interface {
	Show(board [][]*entity.Piece) string
	IncreaseHight(int)error
	DecreaseHight(int)error
	IncreaseWidth(int)error
	DecreaseWidth(int)error
}
