package board

import (
	"tahkteh/internal/entity"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		tag       string
		ops       []fn
		wantBoard *Board
	}{
		{
			tag:       "No option",
			ops:       nil,
			wantBoard: &Board{},
		},
		{
			tag: "with size",
			ops: []fn{WithSize(4)},
			wantBoard: &Board{
				size: 4,
				places: [][]*entity.Piece{
					{}, {}, {}, {},
				},
			},
		},
		{
			tag: "with size and piece",
			ops: []fn{
				WithSize(3),
				Put(0, []*entity.Piece{whitePiece}),
				Put(0, []*entity.Piece{blackPiece}),
				Put(1, []*entity.Piece{blackPiece, blackPiece}),
				Put(-10, nil),
			},
			wantBoard: &Board{
				size: 3,
				places: [][]*entity.Piece{
					{whitePiece, blackPiece}, {blackPiece, blackPiece}, {},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			board := New(tc.ops...)
			if !isEqualBoard(tc.wantBoard, board) {
				t.Fatalf("expected [%v],but got [%v]", tc.wantBoard, board)
			}
		})
	}
}
