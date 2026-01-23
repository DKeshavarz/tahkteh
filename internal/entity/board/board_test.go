package board

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestNewBoard(t *testing.T) {
	tests := []struct {
		tag       string
		size      int
		whiteHome []int
		blackHome []int
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "invalid size",
			size:    0,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:       "invalid white home",
			size:      2,
			whiteHome: []int{5},
			wantErr:   stderr.ErrInvalidArgument,
		},
		{
			tag:       "invalid black home",
			size:      2,
			blackHome: []int{5},
			wantErr:   stderr.ErrInvalidArgument,
		},
		{
			tag:       "valid board",
			size:      5,
			whiteHome: []int{0},
			blackHome: []int{4},
			wantBoard: &Board{
				size:      5,
				places:    make([][]*entity.Piece, 5),
				whiteHome: []int{0},
				blackHome: []int{4},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {

			board, err := NewBoard(tc.size, tc.whiteHome, tc.blackHome)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if !isEqualBoard(tc.wantBoard, board) {
					t.Fatalf("expected player be [%v] but get [%v]",
						tc.wantBoard, board)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
			}
		})
	}
}
