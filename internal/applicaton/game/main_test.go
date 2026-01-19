package game

import (
	"log"
	"tahkteh/internal/applicaton/agent"
	"tahkteh/internal/entity"
	"testing"
)

var (
	testWhitePiece, testBlackPiece *entity.Piece
	testDice                       *entity.Dice
	aiAgent                        agent.Agent
)

func TestMain(m *testing.M) {
	var err error
	testWhitePiece, err = entity.NewPiece(entity.White)
	if err != nil {
		log.Fatalf("expected err be nil but get [%s]", err)
	}

	testBlackPiece, err = entity.NewPiece(entity.Black)
	if err != nil {
		log.Fatalf("expected err be nil but get [%s]", err)
	}

	testDice, err = entity.NewDice(1, 6)
	if err != nil {
		log.Fatalf("expected err be nil but get [%s]", err)
	}


	aiAgent = agent.New()
	m.Run()
}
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

func isEqualGameStatus(a, b *GameStatus, checkDice bool) bool {
	if a == nil || b == nil {
		return false
	}

	if a.Turn != b.Turn {
		return false
	}

	if checkDice && !equalSlice(a.Dices, b.Dices) {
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

func isEqualBoards(a, b [][]*entity.Piece) bool {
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
