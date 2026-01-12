package applicaton

import (
	"log"
	"tahkteh/internal/entity"
)

func equalSlice(a, b []int) bool {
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

func isEqualGameStatus(a, b *gameStatus, checkDice bool) bool {
	if a == nil || b == nil {
		return false
	}

	if a.Turn != b.Turn {
		return false
	}

	if checkDice && !equalSlice(a.Dices, b.Dices){
		return false
	}
	
	return isEqualBoards(a.Board, b.Board)
}

func creatPiece(count int, color entity.Color) (res []*entity.Piece) {
	for range count {
		p, err := entity.NewPiece(color)
		if err != nil {
			log.Fatalf("err happend : %s", err.Error())
		}
		res = append(res, p)
	}
	return
}

func isEqualBoards(a, b [][]*entity.Piece) bool{
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}

		for j := range a[i] {
			if *a[i][j] != *b[i][j] {
				return false
			}
		}
	}

	return true
}
