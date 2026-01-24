package command

import (
	"errors"
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestInCmd(t *testing.T) {
	tests := []struct {
		tag     string
		game    game.GameController
		to      int
		wantErr error
	}{
		{
			tag: "there is nothing out",
			game: &mockGameController{
				haveOut: false,
			},
			to:      2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "put piece not home",
			game: &mockGameController{
				colorTurn: entity.White,
				haveOut: true,
			},
			to:      2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "move without dice",
			game: &mockGameController{
				colorTurn: entity.White,
				haveDice: false,
				haveOut: true,
			},
			to:      23,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "can't put piece",
			game: &mockGameController{
				colorTurn: entity.Black,
				haveDice: true,
				haveOut: true,
				bringOut: stderr.ErrInvalidRequest,
			},
			to:      5,
			wantErr: stderr.ErrInvalidRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := InCmd(tc.game, tc.to).Execute()
			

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
