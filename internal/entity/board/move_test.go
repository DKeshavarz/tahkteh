package board

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestMove(t *testing.T) {
	board, err := NewBoard(5, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(0, blackPiece)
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
		from, to  int
		color     entity.Color
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "invalid source",
			from:    -1,
			to:      5,
			color:   entity.White,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "invalid destiation",
			from:    1,
			to:      50,
			color:   entity.White,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "Empty house",
			from:    3,
			to:      4,
			color:   entity.White,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Invalid colors stacking",
			from:    1,
			to:      0,
			color:   entity.White,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:     "Invalid color as argument",
			from:    1,
			to:      2,
			color:   "blue",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "Invalid colors moving",
			from:    1,
			to:      2,
			color:   entity.Black,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag:   "valid move whitout hiting",
			from:  1,
			to:    2,
			color: entity.White,
			wantBoard: &Board{
				size: 5,
				places: [][]*entity.Piece{
					{blackPiece, blackPiece}, {}, {whitePiece}, {}, {},
				},
			},
		},
		{
			tag:   "valid move whit hiting",
			from:  0,
			to:    2,
			color: entity.Black,
			wantBoard: &Board{
				size: 5,
				places: [][]*entity.Piece{
					{blackPiece}, {}, {blackPiece}, {}, {},
				},
				whiteOuts: []*entity.Piece{whitePiece},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := board.Move(tc.from, tc.to, tc.color)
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
