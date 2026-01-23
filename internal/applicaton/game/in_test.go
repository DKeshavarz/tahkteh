package game

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestIn(t *testing.T) {
	board, _ := board.NewBoard(10, []int{0, 1, 2}, []int{7, 8, 9})
	board.Put(0, testWhitePiece)
	board.Put(0, testBlackPiece)
	board.Put(0, testWhitePiece)

	tests := []struct {
		tag            string
		gameController *gameController
		to             int
		wantErr        error
		wantGameStatus *GameStatus
		checkDice      bool
	}{
		{
			tag: "In whitout dice for white",
			gameController: &gameController{
				turn:  1,
				dice:  testDice,
				board: board,
				moves: []int{1, 2},
			},
			to:      2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "In whitout dice for black",
			gameController: &gameController{
				turn:  2,
				dice:  testDice,
				board: board,
				moves: []int{1, 2},
			},
			to:      7,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "In Outside home",
			gameController: &gameController{
				turn:  2,
				dice:  testDice,
				board: board,
				moves: []int{1, 4},
			},
			to:      6,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Valid move without turn change",
			gameController: &gameController{
				turn:  1,
				dice:  testDice,
				board: board,
				moves: []int{2, 4},
			},
			to: 8,
			wantGameStatus: &GameStatus{
				Turn:  1,
				Dices: []int{4},
				Board: [][]*entity.Piece{
					{testWhitePiece}, {}, {}, {}, {},
					{}, {}, {}, {testWhitePiece}, {},
				},
			},
			checkDice: true,
		},
		{
			tag: "Valid move with turn change",
			gameController: &gameController{
				turn:  2,
				dice:  testDice,
				board: board,
				moves: []int{2},
			},
			to: 1,
			wantGameStatus: &GameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					{testWhitePiece}, {testBlackPiece}, {}, {}, {},
					{}, {}, {}, {testWhitePiece}, {},
				},
			},
			checkDice: false,
		},
		{
			tag: "Invalid move catch by board",
			gameController: &gameController{
				turn:  1,
				dice:  testDice,
				board: board,
				moves: []int{2},
			},
			to:      8,
			wantErr: stderr.ErrInvalidRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			gameStatus, err := tc.gameController.In(tc.to)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {

				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}

				if !isEqualGameStatus(tc.wantGameStatus, gameStatus, tc.checkDice) {
					t.Fatalf("expected be [%v] \n\nbut get [%v]",
						tc.wantGameStatus, gameStatus)
				}

			}

		})
	}
}
