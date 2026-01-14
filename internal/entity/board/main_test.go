package board

import (
	"fmt"
	"log"
	"tahkteh/internal/entity"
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

	for i := range a.size {
		if len(a.places[i]) != len(b.places[i]) {
			return false
		}
		for j := range a.places[i] {
			if a.places[i][j] != b.places[i][j] {
				fmt.Println("differnt")
				return false
			}
		}
	}

	if equal := isEqualSlice(a.whiteHome, b.whiteHome); !equal {
		return false
	}

	if equal := isEqualSlice(a.blackHome, b.blackHome); !equal {
		return false
	}
	return true
}

func isEqualSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
