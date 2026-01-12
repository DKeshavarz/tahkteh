package applicaton

import (
	"errors"
	"tahkteh/internal/entity"
	"testing"
)

func TestMove(t *testing.T) {
	whitePiece, err := entity.NewPiece(entity.White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	blackPiece, err := entity.NewPiece(entity.Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board, err := entity.NewBoard(10)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board.Put(8, whitePiece)
	board.Put(1, blackPiece)

	dice, err := entity.NewDice(1, 6)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	gameController := &gameController{
		turn:  1,
		dice:  dice,
		board: board,
		moves: []int{3, 1},
	}
	var servie GameController
	servie = gameController

	tests := []struct {
		tag            string
		to, from       int
		wantErr        error
		checkDice      bool
		wantGameStatus *gameStatus
	}{
		{
			tag:     "Try move empty house",
			from:    2,
			to:      1,
			wantErr: entity.ErrInvliadRequest,
		},
		{
			tag:     "Move uposite direction",
			from:    8,
			to:      9,
			wantErr: ErrInvalidRequest,
		},
		{
			tag:     "Source is equal to destination",
			from:    8,
			to:      8,
			wantErr: ErrInvalidRequest,
		},
		{
			tag:     "Invalid color moving",
			from:    1,
			to:      0,
			wantErr: entity.ErrInvliadRequest,
		},
		{
			tag:     "Moving without dice",
			from:    8,
			to:      6,
			wantErr: ErrInvalidRequest,
		},
		{
			tag:  "valid move without turn change",
			from: 8,
			to:   7,
			wantGameStatus: &gameStatus{
				Turn:  1,
				Dices: []int{3},
				Board: [][]*entity.Piece{
					{}, {blackPiece}, {}, {}, {}, {}, {}, {whitePiece}, {}, {},
				},
			},
		},
		{
			tag:  "valid move wit turn change",
			from: 7,
			to:   4,
			checkDice: false,
			wantGameStatus: &gameStatus{
				Turn:  2,
				Board: [][]*entity.Piece{
					{}, {blackPiece}, {}, {}, {whitePiece}, {}, {}, {}, {}, {},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			gameStatus, err := servie.Move(tc.from, tc.to)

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

				if tc.checkDice && !equalSlice(tc.wantGameStatus.Dices, gameStatus.Dices) {
					t.Fatalf("expected be [%v] but get [%v]",
						tc.wantGameStatus.Dices, gameStatus.Dices)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}
			}

		})
	}
}

// -------------------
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
