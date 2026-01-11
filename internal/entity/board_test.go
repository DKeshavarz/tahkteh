package entity

import (
	"errors"
	"testing"
)

func TestNewBoard(t *testing.T) {
	tests := []struct {
		tag       string
		size      int
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "invalid size",
			size:    0,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:  "valid board",
			size: 5,
			wantBoard: &Board{
				size:   5,
				places: make([][]*Piece, 5),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {

			board, err := NewBoard(tc.size)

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

// -------- helper -------------
func isEqualBoard(a, b *Board) bool {
	if a == nil || b == nil {
		return false
	}

	if a.size != b.size {
		return false
	}

	for i := range a.size {
		if len(a.places[i]) != len(b.places[i]) {
			return false
		}
		for j := range a.places[i] {
			if a.places[i][j] != b.places[i][j] {
				return false
			}
		}
	}
	return true
}

func TestPut_basic(t *testing.T) {
	tests := []struct {
		tag     string
		place   int
		piece   *Piece
		wantErr error
	}{
		{
			tag:     "negetive place",
			place:   -7,
			piece:   &Piece{Black},
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "more that board size",
			place:   100,
			piece:   &Piece{Black},
			wantErr: ErrInvlidArgument,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			b, err := NewBoard(20)
			if err != nil {
				t.Fatalf("expected err be nil but get [%s]", err)
			}
			err = b.Put(tc.place, tc.piece)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error be [%s] but get [%s]",
					tc.wantErr, err)
			}

		})
	}
}

func TestPut_diferentColors(t *testing.T) {
	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	b, err := NewBoard(20)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if !errors.Is(err, ErrInvliadRequest) {
		t.Fatalf("expected error be [%s] but get [%s]",
			ErrInvliadRequest, err)
	}
}
