package board

import (
	"log"
	"tahkteh/internal/entity"
	"tahkteh/pkg/helper"
	"testing"
)

var (
	blackPiece *entity.Piece
	whitePiece *entity.Piece
)

func TestMain(m *testing.M) {
	var err error
	blackPiece, err = entity.NewPiece(entity.Black)
	if err != nil {
		log.Fatal(err)
	}

	whitePiece, err = entity.NewPiece(entity.White)
	if err != nil {
		log.Fatal(err)
	}
	m.Run()
}

func isEqualBoard(a, b *Board) bool {
	if a == nil || b == nil {
		return false
	}

	if a.size != b.size {
		return false
	}

	if equal := helper.IsEqualBoards(a.places, b.places); !equal {
		return false
	}

	if equal := helper.IsEqualSlice(a.whiteHome, b.whiteHome); !equal {
		return false
	}

	if equal := helper.IsEqualSlice(a.blackHome, b.blackHome); !equal {
		return false
	}

	if equal := isEqualPieces(a.blackOuts, b.blackOuts); !equal {
		return false
	}

	if equal := isEqualPieces(a.whiteOuts, b.whiteOuts); !equal {
		return false
	}
	return true
}

func isEqualPieces(a, b []*entity.Piece) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if *a[i] != *b[i] {
			return false
		}
	}

	return true
}
