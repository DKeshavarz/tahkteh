package viewer

import "tahkteh/internal/entity"

type Board interface {
	Show(board [][]*entity.Piece) string
}
