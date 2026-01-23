package board

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestIn(t *testing.T) {
	tests := []struct {
		tag       string
		board     *Board
		to        int
		color     entity.Color
		wantErr   error
		wantBoard *Board
	}{
		{
			tag: "Invalid house out of board",
			board: &Board{
				size:   2,
				places: [][]*entity.Piece{{}, {}},
			},
			to:      100,
			color:   entity.Black,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag: "Invalid color as argument",
			board: &Board{
				size:   2,
				places: [][]*entity.Piece{{}, {}},
			},
			to:      1,
			color:   "bad color",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag: "Empty out's for color",
			board: &Board{
				size:   2,
				places: [][]*entity.Piece{{}, {}},
			},
			to:      1,
			color:   entity.White,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "In color white without hitting",
			board: &Board{
				size:      2,
				places:    [][]*entity.Piece{{}, {}},
				whiteOuts: []*entity.Piece{whitePiece},
			},
			to:    0,
			color: entity.White,
			wantBoard: &Board{
				size:      2,
				places:    [][]*entity.Piece{{whitePiece}, {}},
				whiteOuts: []*entity.Piece{},
			},
		},
		{
			tag: "In color black with hitting",
			board: &Board{
				size:      2,
				places:    [][]*entity.Piece{{}, {whitePiece}},
				blackOuts: []*entity.Piece{blackPiece},
			},
			to:    1,
			color: entity.Black,
			wantBoard: &Board{
				size:      2,
				places:    [][]*entity.Piece{{}, {blackPiece}},
				whiteOuts: []*entity.Piece{whitePiece},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.board.In(tc.to, tc.color)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]", stderr.ErrInvalidRequest, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}

				if !isEqualBoard(tc.wantBoard, tc.board) {
					t.Fatalf("expected [%v] nil but get \n[%v]", tc.wantBoard, tc.board)
				}
			}
		})
	}
}

func TestRemeber(t *testing.T) {
	// what happend when you can't put ?
	t.Fatal("rember me")
}