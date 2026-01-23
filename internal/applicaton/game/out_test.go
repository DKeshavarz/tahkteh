package game

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestOut(t *testing.T) {
	//Use builder disghn patter
	board1, err := board.NewBoard(20, []int{0, 1, 2, 3, 4}, []int{19, 18, 17, 16, 15})
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board1.Put(1, testBlackPiece)
	board1.Put(2, testWhitePiece)

	board2, err := board.NewBoard(20, []int{0, 1, 2, 3, 4}, []int{19, 18, 17, 16, 15})
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board2.Put(19, testBlackPiece)
	board2.Put(18, testWhitePiece)

	deafaultBoard, err := board.NewBoard(24, []int{0, 1, 2, 3, 4, 5}, []int{18, 19, 20, 21, 22, 23})
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	deafaultBoard.Put(0, testBlackPiece)
	deafaultBoard.Put(2, testWhitePiece)

	tests := []struct {
		tag            string
		gameController *gameController
		from           int
		wantErr        error
		checkDice      bool
		wantGameStatus *GameStatus
	}{
		{
			tag: "Out empty house",
			gameController: &gameController{
				turn:  1,
				board: board1,
				dice:  testDice,
				moves: []int{1},
			},
			from:    0,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Out opponent color",
			gameController: &gameController{
				turn:  1,
				board: board1,
				dice:  testDice,
				moves: []int{2},
			},
			from:    1,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Out color black when pieces aren't home",
			gameController: &gameController{
				turn:  2,
				board: board1,
				dice:  testDice,
				moves: []int{2},
			},
			from:    1,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Out color white when pieces aren't home",
			gameController: &gameController{
				turn:  1,
				board: board2,
				dice:  testDice,
				moves: []int{2},
			},
			from:    18,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Move Black without dice",
			gameController: &gameController{
				turn:  2,
				board: board2,
				dice:  testDice,
				moves: []int{1},
			},
			from:    18,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Move white without dice",
			gameController: &gameController{
				turn:  1,
				board: board1,
				dice:  testDice,
				moves: []int{4},
			},
			from:    2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Valid white move without turn change",
			gameController: &gameController{
				turn:  1,
				board: board1,
				dice:  testDice,
				moves: []int{3, 5},
			},
			from: 2,
			wantGameStatus: &GameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					{}, {testBlackPiece}, {}, {}, {},
					{}, {}, {}, {}, {},
					{}, {}, {}, {}, {},
					{}, {}, {}, {}, {},
				},
			},
		},
		{
			tag: "Valid black move turn change",
			gameController: &gameController{
				turn:  2,
				board: board2,
				dice:  testDice,
				moves: []int{1},
			},
			from: 19,
			wantGameStatus: &GameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					{}, {}, {}, {}, {},
					{}, {}, {}, {}, {},
					{}, {}, {}, {}, {},
					{}, {}, {}, {testWhitePiece}, {},
				},
			},
		},
		{
			tag: "Valid white move on deafault and turn change",
			gameController: &gameController{
				turn:  1,
				board: deafaultBoard,
				dice:  testDice,
				moves: []int{3},
			},
			from: 2,
			wantGameStatus: &GameStatus{
				Turn: 2,
				Board: [][]*entity.Piece{
					{testBlackPiece}, {}, {}, {}, {}, {},
					{}, {}, {}, {}, {}, {},
					{}, {}, {}, {}, {}, {},
					{}, {}, {}, {}, {}, {},
				},
			},
		},
		{
			tag: "Invalid black move on deafault not home",
			gameController: &gameController{
				turn:  2,
				board: deafaultBoard,
				dice:  testDice,
				moves: []int{1},
			},
			from:    0,
			wantErr: stderr.ErrInvalidRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			gameStatus, err := tc.gameController.Out(tc.from)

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
