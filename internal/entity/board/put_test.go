package board

import (
	"errors"
	"tahkteh/internal/entity"
	"testing"
)

func TestPut_basic(t *testing.T) {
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
	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if !errors.Is(err, entity.ErrInvliadRequest) {
		t.Fatalf("expected err be [%s]  but get [%s]", entity.ErrInvliadRequest, err)
	}
}

func TestPut_diferentColorsHit(t *testing.T) {
	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	if len(b.blackOuts) != 1 && *b.blackOuts[0] == *blackPiece {
		t.Fatalf("expected black piece moved out but outs ar [%v]", b.blackOuts)
	}

	if len(b.places[0]) != 0 && *b.places[0][0] != *whitePiece {
		t.Fatal("expected white piece in place but not!")
	}
}
