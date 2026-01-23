package game

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestMove(t *testing.T) {

	board, err := board.NewBoard(10, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board.Put(8, testWhitePiece)
	board.Put(1, testBlackPiece)

	gameController := &gameController{
		turn:  1,
		dice:  testDice,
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
		wantGameStatus *GameStatus
	}{
		{
			tag:     "Try move empty house",
			from:    2,
			to:      1,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Move uposite direction",
			from:    8,
			to:      9,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Source is equal to destination",
			from:    8,
			to:      8,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Invalid color moving",
			from:    1,
			to:      0,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Moving without dice",
			from:    8,
			to:      6,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:  "valid move without turn change",
			from: 8,
			to:   7,
			wantGameStatus: &GameStatus{
				Turn:  1,
				Dices: []int{3},
				Board: [][]*entity.Piece{
					{}, {testBlackPiece}, {}, {}, {}, {}, {}, {testWhitePiece}, {}, {},
				},
			},
		},
		{
			tag:       "valid move with turn change",
			from:      7,
			to:        4,
			checkDice: false,
			wantGameStatus: &GameStatus{
				Turn: 2,
				Board: [][]*entity.Piece{
					{}, {testBlackPiece}, {}, {}, {testWhitePiece}, {}, {}, {}, {}, {},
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

				if !isEqualGameStatus(tc.wantGameStatus, gameStatus, tc.checkDice) {
					t.Fatalf("expected be [%v] \n\nbut get [%v]",
						tc.wantGameStatus, gameStatus)
				}

				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}
			}

		})
	}
}

func TestMove_MoveWhenHaveOut(t *testing.T) {
	board, err := board.NewBoard(10, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}
	board.Put(1, testWhitePiece)
	board.Put(1, testBlackPiece)
	board.Put(5, testWhitePiece)

	gameController := &gameController{
		turn:  1,
		dice:  testDice,
		board: board,
		moves: []int{3, 1},
	}

	var servie GameController
	servie = gameController

	_, err = servie.Move(5, 4)
	if !errors.Is(err, stderr.ErrInvalidRequest) {
		t.Fatalf("expected error be [%s] but get [%s]", stderr.ErrInvalidRequest, err)
	}
}
