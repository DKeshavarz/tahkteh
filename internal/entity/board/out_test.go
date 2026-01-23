package board

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestOut(t *testing.T) {
	board, err := NewBoard(3, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(1, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag       string
		from      int
		color     entity.Color
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "Invalid house",
			from:    21,
			color:   entity.White,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "Invalid house (board size)",
			from:    3,
			color:   entity.White,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "Wrong color argument",
			from:    0,
			color:   "some randon color",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "Empty house",
			from:    2,
			color:   entity.White,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Wrong color argument",
			from:    0,
			color:   "some randon color",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:   "Valid out white",
			from:  1,
			color: entity.White,
			wantBoard: &Board{
				size: 3,
				places: [][]*entity.Piece{
					{blackPiece}, {}, {},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := board.Out(tc.from, tc.color)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]", stderr.ErrInvalidRequest, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}

				if !isEqualBoard(tc.wantBoard, board) {
					t.Fatalf("expected err [%v] nil but get \n[%v]", tc.wantBoard, board)
				}
			}
		})
	}
}
