package command

import (
	"errors"
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestPick(t *testing.T) {
	tests := []struct {
		tag     string
		game    game.GameController
		from    int
		wantErr error
	}{
		{
			tag: "out when your not all home",
			game: &mockGameController{
				colorTurn: entity.Black,
			},
			from:    24,
			wantErr: stderr.ErrInvalidRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			cmd := OutCmd(tc.game, tc.from)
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
