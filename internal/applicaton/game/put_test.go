package game

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestPut(t *testing.T) {
	tests := []struct {
		tag      string
		game     *gameController
		house    int
		piece    *entity.Piece
		wantErr  error
		wantGame *gameController
	}{
		{
			tag: "Put on non excisting house",
			game: &gameController{
				turn:  1,
				board: board.New(
					board.WithSize(4),
				),
			},
			house:   5,
			piece:   testWhitePiece,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag: "Put white color on black turn",
			game: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(5),
					board.Put(1, []*entity.Piece{testWhitePiece}),
				),
			},
			house:   1,
			piece:   testWhitePiece,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Put black with hitting white",
			game: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(5),
					board.Put(2, []*entity.Piece{testWhitePiece}),
				),
			},
			house: 2,
			piece: testBlackPiece,
			wantGame: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(5),
					board.Put(2, []*entity.Piece{testBlackPiece}),
				),
				outs: []*entity.Piece{testWhitePiece},
			},
		},
		{
			tag: "Put black on black",
			game: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(10),
					board.Put(0, []*entity.Piece{testBlackPiece, testBlackPiece}),
				),
			},
			house: 0,
			piece: testBlackPiece,
			wantGame: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(10),
					board.Put(0, []*entity.Piece{testBlackPiece, testBlackPiece, testBlackPiece}),

				),
			},
		},
		{
			tag: "Put black on white stack",
			game: &gameController{
				turn:  2,
				board: board.New(
					board.WithSize(1),
					board.Put(0, []*entity.Piece{testBlackPiece, testBlackPiece}),
				),
			},
			house: 0,
			piece: testWhitePiece,
			wantErr: stderr.ErrInvalidRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.game.Put(tc.house, tc.piece)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s], but hut [%s]", tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected nil, but hut [%s]", err)
				}
				if !tc.wantGame.equal(tc.game) {
					t.Fatalf("expected [%v], but hut [%v]", tc.wantGame, tc.game)
				}
			}
		})
	}
}
func TestPick(t *testing.T) {
	testBoard, _ := board.NewBoard(3, nil, nil)
	testBoard.Put(0, testWhitePiece)
	testBoard.Put(0, testWhitePiece)
	testBoard.Put(1, testBlackPiece)

	tests := []struct {
		tag       string
		game      GameController
		house     int
		wantPiece *entity.Piece
		wantErr   error
	}{
		{
			tag: "get empty house",
			game: &gameController{
				turn:  1,
				board: testBoard,
			},
			house:   2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Pick wrong color",
			game: &gameController{
				turn:  1,
				board: testBoard,
			},
			house:   1,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Valid pick",
			game: &gameController{
				turn:  1,
				board: testBoard,
			},
			house:     0,
			wantPiece: testWhitePiece,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			piece, err := tc.game.Pick(tc.house)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s], but hut [%s]", tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected nil, but hut [%s]", err)
				}

				if piece == nil || *piece != *tc.wantPiece {
					t.Fatalf("expected [%v], but hut [%v]", tc.wantPiece, piece)
				}
			}
		})
	}
}
