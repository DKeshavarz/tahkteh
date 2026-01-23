package game

import (
	"errors"
	"tahkteh/internal/applicaton/agent"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestRegisterPlayer(t *testing.T) {
	tests := []struct {
		tag              string
		player1, player2 string
		wantErr          error
		wantGameStatus   *GameStatus
		diceHigh         int
		diceLow          int
	}{
		{
			tag:     "invalid name",
			player1: "to_fucking_long_name",
			player2: "reza",
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "valid request",
			player1: "ali",
			player2: "reza",
			wantGameStatus: &GameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					creatPiece(2, entity.Black), {}, {}, {}, {}, creatPiece(5, entity.White),
					{}, creatPiece(3, entity.White), {}, {}, {}, creatPiece(5, entity.Black),
					creatPiece(5, entity.White), {}, {}, {}, creatPiece(3, entity.Black), {},
					creatPiece(5, entity.Black), {}, {}, {}, {}, creatPiece(2, entity.White),
				},
			},
			diceHigh: 6,
			diceLow:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			ai := agent.New()
			service := New(ai, nil)
			gameStatus, err := service.RegisterPlayer(tc.player1, tc.player2)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if !isEqualGameStatus(tc.wantGameStatus, gameStatus, false) {
					t.Fatalf("expected be [%v] \n\nbut get [%v]",
						tc.wantGameStatus, gameStatus)
				}

				if !(tc.diceLow <= min(gameStatus.Dices[0], gameStatus.Dices[1]) &&
					min(gameStatus.Dices[0], gameStatus.Dices[1]) <= tc.diceHigh) {
					t.Fatalf("expected be between [%d] to [%d] but get [%v]",
						tc.diceLow, tc.diceHigh, gameStatus.Dices)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
				gamecontroller, ok := service.(*gameController)
				if !ok || gamecontroller.usingAgent {
					t.Fatal("expected not using agent")
				}
			}

		})
	}
}

func TestRegisterWithAI(t *testing.T) {
	ai := agent.New()

	tests := []struct {
		tag            string
		player         string
		agent          agent.Agent
		wantErr        error
		wantGameStatus *GameStatus
		diceHigh       int
		diceLow        int
	}{
		{
			tag:     "Invalid name",
			player:  "bog fuckinnnnnnnnnng name",
			agent:   ai,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "No agent provided",
			player:  "ali",
			agent:   nil,
			wantErr: stderr.ErrInternal,
		},
		{
			tag:    "Valid request",
			player: "ali",
			agent:  ai,
			wantGameStatus: &GameStatus{
				Turn: 1,
				Board: [][]*entity.Piece{
					creatPiece(2, entity.Black), {}, {}, {}, {}, creatPiece(5, entity.White),
					{}, creatPiece(3, entity.White), {}, {}, {}, creatPiece(5, entity.Black),
					creatPiece(5, entity.White), {}, {}, {}, creatPiece(3, entity.Black), {},
					creatPiece(5, entity.Black), {}, {}, {}, {}, creatPiece(2, entity.White),
				},
			},
			diceHigh: 6,
			diceLow:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {

			service := New(tc.agent, nil)
			gameStatus, err := service.RegisterWithAI(tc.player)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
				if !(tc.diceLow <= min(gameStatus.Dices[0], gameStatus.Dices[1]) &&
					min(gameStatus.Dices[0], gameStatus.Dices[1]) <= tc.diceHigh) {
					t.Fatalf("expected be between [%d] to [%d] but get [%v]",
						tc.diceLow, tc.diceHigh, gameStatus.Dices)
				}
				if !isEqualGameStatus(tc.wantGameStatus, gameStatus, false) {
					t.Fatalf("expected be [%v] \n\nbut get [%v]",
						tc.wantGameStatus, gameStatus)
				}
				gamecontroller, ok := service.(*gameController)
				if !ok || !gamecontroller.usingAgent {
					t.Fatal("expected using agent")
				}

			}
		})

	}
}
