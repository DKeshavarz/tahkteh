package board

import (
	"errors"
	"tahkteh/internal/entity"
	"testing"
)

func TestPut_basic(t *testing.T) {
	blackPiece, err := entity.NewPiece(entity.Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag     string
		place   int
		piece   *entity.Piece
		wantErr error
	}{
		{
			tag:     "negetive place",
			place:   -7,
			piece:   blackPiece,
			wantErr: entity.ErrInvlidArgument,
		},
		{
			tag:     "more that board size",
			place:   100,
			piece:   blackPiece,
			wantErr: entity.ErrInvlidArgument,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			b, err := NewBoard(20, nil, nil)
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

func TestPut_differntColorNotStack(t *testing.T) {
	blackPiece, err := entity.NewPiece(entity.Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece1, err := entity.NewPiece(entity.White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece2, err := entity.NewPiece(entity.White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece1)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece2)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if !errors.Is(err, entity.ErrInvliadRequest) {
		t.Fatalf("expected err be [%s]  but get [%s]", entity.ErrInvliadRequest, err)
	}
}

