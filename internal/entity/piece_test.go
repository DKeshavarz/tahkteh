package entity

import (
	"errors"
	"testing"
)

func TestNewPiece(t *testing.T) {
	tests := []struct {
		tag        string
		color      Color
		wantErr    error
		wantPiece *Piece
	}{
		{
			tag: "invalid color",
			color: "somthing",
			wantErr: ErrInvlidArgument,
		},
		{
			tag: "valid piece",
			color: Black,
			wantPiece: &Piece{color: Black},
		},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			piece, err := NewPiece(tc.color)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if piece == nil || *piece != *tc.wantPiece {
					t.Fatalf("expected be [%s] but get [%s]",
						tc.wantPiece, piece)
				}
				if err != nil {
					t.Fatalf("expected error be nil but get [%s]",
						err)
				}
			}
		})
	}
}
