package entity

import (
	"errors"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestNewPlayer(t *testing.T) {
	tests := []struct {
		tag        string
		color      Color
		name       string
		wantErr    error
		wantPlayer *Player
	}{
		{
			tag:     "invalid color",
			color:   "blue",
			name:    "ali",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "invalid name",
			color:   Black,
			name:    "aliiiiiiiiiiiiiiiiiiiiiii",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:        "valid",
			color:      Black,
			name:       "ali",
			wantErr:    nil,
			wantPlayer: &Player{name: "ali", color: Black},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			player, err := NewPlayer(tc.name, tc.color)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if player == nil || *player != *tc.wantPlayer {
					t.Fatalf("expected player be [%s] but get [%s]",
						tc.wantPlayer, player)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
			}
		})
	}
}
