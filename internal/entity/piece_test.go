package entity

import (
	"errors"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestNewPiece(t *testing.T) {
	tests := []struct {
		tag       string
		color     Color
		wantErr   error
		wantPiece *Piece
	}{
		{
			tag:     "invalid color",
			color:   "somthing",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:       "valid piece",
			color:     Black,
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

func TestColor(t *testing.T) {
	tests := []struct {
		tag       string
		piece     *Piece
		wantColor Color
	}{
		{
			tag:       "getting white color",
			piece:     &Piece{color: White},
			wantColor: White,
		},
		{
			tag:       "getting Black color",
			piece:     &Piece{color: Black},
			wantColor: Black,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			color := tc.piece.Color()

			if color != tc.wantColor {
				t.Fatalf("expected [%s] but get [%s]", tc.wantColor, color)
			}
		})
	}
}
