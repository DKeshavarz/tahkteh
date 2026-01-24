package command

import (
	"errors"
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestMoveCmd(t *testing.T) {
	blackPiece, _ := entity.NewPiece(entity.Black)

	tests := []struct {
		tag        string
		controller game.GameController
		from, to   int
		wantErr    error
	}{
		{
			tag:        "Can't move beacuse piece is out",
			controller: &mockGameController{haveOut: true, colorTurn: entity.White, haveDice: true},
			from:       5,
			to:         4,
			wantErr:    stderr.ErrInvalidRequest,
		},
		{
			tag:        "White move oposited direction",
			controller: &mockGameController{colorTurn: entity.White},
			from:       5,
			to:         6,
			wantErr:    stderr.ErrInvalidRequest,
		},
		{
			tag:        "Black move oposited direction",
			controller: &mockGameController{colorTurn: entity.Black},
			from:       18,
			to:         17,
			wantErr:    stderr.ErrInvalidRequest,
		},
		{
			tag:        "Move without dice",
			controller: &mockGameController{colorTurn: entity.Black},
			from:       18,
			to:         19,
			wantErr:    stderr.ErrInvalidRequest,
		},
		{
			tag: "Play with opponent piece",
			controller: &mockGameController{
				colorTurn: entity.Black,
				haveDice:  true,
				pickErr:   stderr.ErrInvalidRequest,
			},
			from:    18,
			to:      20,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "Put piece in wrong place",
			controller: &mockGameController{
				colorTurn: entity.Black,
				haveDice:  true,
				pickPiece: blackPiece,
				putErr:    stderr.ErrInvalidRequest,
			},
			from:    18,
			to:      20,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "valid move",
			controller: &mockGameController{
				colorTurn: entity.Black,
				haveDice:  true,
				pickPiece: blackPiece,
			},
			from:    18,
			to:      20,
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			cmd := MoveCmd(tc.controller, tc.from, tc.to)
			err := cmd.Execute()

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s] but got [%s]", tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected nil but got [%s]", err)
				}
			}
		})
	}
}
