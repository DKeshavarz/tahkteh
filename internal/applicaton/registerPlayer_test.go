package applicaton

import (
	"errors"
	"log"
	"tahkteh/internal/entity"
	"testing"
)

func TestRegisterPlayer(t *testing.T) {
	tests := []struct {
		tag              string
		player1, player2 string
		wantErr          error
		wantGameStatus   *gameStatus
		diceHigh         int
		diceLow          int
	}{
		{
			tag:     "invalid name",
			player1: "aliiiiiiiiiiiii",
			player2: "reza",
			wantErr: entity.ErrInvlidArgument,
		},
		{
			tag:     "valid request",
			player1: "ali",
			player2: "reza",
			wantGameStatus: &gameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					creatPiece(2, entity.Black), {}, {}, {}, creatPiece(5, entity.White),
					{}, creatPiece(3, entity.White), {}, {}, creatPiece(5, entity.Black),
					creatPiece(5, entity.White), {}, {}, creatPiece(3, entity.Black), {},
					creatPiece(5, entity.Black), {}, {}, {}, creatPiece(2, entity.White),
				},
			},
			diceHigh: 6,
			diceLow:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			service := New()
			gameStatus, err := service.RegisterPlayer(tc.player1, tc.player2)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if !isEqualGameStatus(tc.wantGameStatus, gameStatus) {
					t.Fatalf("expected be [%v] \n\nbut get [%v]",
						tc.wantGameStatus, gameStatus)
				}

				if !(tc.diceLow <= min(gameStatus.Dices[0], gameStatus.Dices[1]) &&
					min(gameStatus.Dices[0], gameStatus.Dices[1]) <= tc.diceHigh) {
						t.Fatalf("expected be between [%d] to [%d] but get [%v]",
						tc.diceLow, tc.diceHigh, gameStatus.Dices)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
			}

		})
	}
}

// ------------------------------------------------------
func isEqualGameStatus(a, b *gameStatus) bool {
	if a == nil || b == nil {
		return false
	}

	if a.Turn != b.Turn {
		return false
	}

	if len(a.Board) != len(b.Board) {
		return false
	}

	for i := range a.Board {
		if len(a.Board[i]) != len(b.Board[i]) {
			return false
		}
		for j := range a.Board[i] {
			if *a.Board[i][j] != *b.Board[i][j] {
				return false
			}
		}
	}
	return true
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
