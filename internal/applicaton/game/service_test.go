package game

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestCurrentColor(t *testing.T) {
	tests := []struct {
		tag           string
		service       *gameController
		expectedColor entity.Color
	}{
		{
			tag:           "White turn",
			service:       &gameController{turn: 1},
			expectedColor: entity.White,
		},
		{
			tag:           "Black turn",
			service:       &gameController{turn: 2},
			expectedColor: entity.Black,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			color := tc.service.CurrentColor()
			if color != tc.expectedColor {
				t.Fatalf("expected [%s], but get [%s]", tc.expectedColor, color)
			}
		})
	}
}

func TestHaveMove(t *testing.T) {
	tests := []struct {
		tag      string
		service  *gameController
		number   int
		expected bool
	}{
		{
			tag:      "Have dice",
			service:  &gameController{moves: []int{1, 2}},
			number:   2,
			expected: true,
		},
		{
			tag:      "Do not have dice",
			service:  &gameController{moves: []int{1, 2}},
			number:   5,
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			exist := tc.service.HaveMove(tc.number)
			if exist != tc.expected {
				t.Fatal("expected ", tc.expected, "but get ", exist)
			}
		})
	}
}

func TestEqual(t *testing.T) {
	p1, _ := entity.NewPlayer("player 1", entity.White)
	p2, _ := entity.NewPlayer("player 2", entity.Black)
	tests := []struct {
		tag      string
		a, b     *gameController
		expected bool
	}{
		{
			tag: "differnt on turn",
			a: &gameController{
				turn: 1,
			},
			b: &gameController{
				turn: 2,
			},
			expected: false,
		},
		{
			tag: "differnt on player",
			a: &gameController{
				turn:    2,
				players: []*entity.Player{p1},
			},
			b: &gameController{
				turn:    2,
				players: []*entity.Player{p2},
			},
			expected: false,
		},
		{
			tag: "differnt on boards",
			a: &gameController{
				turn:    2,
				players: []*entity.Player{p1, p2},
				board:   board.New(board.WithSize(5)),
			},
			b: &gameController{
				turn:    2,
				players: []*entity.Player{p1, p2},
				board:   board.New(board.WithSize(2)),
			},
			expected: false,
		},
		{
			tag: "differnt on outs",
			a: &gameController{
				turn:    2,
				players: []*entity.Player{p1, p2},
				board:   board.New(board.WithSize(2)),
				outs:    []*entity.Piece{testWhitePiece},
			},
			b: &gameController{
				turn:    2,
				players: []*entity.Player{p1, p2},
				board:   board.New(board.WithSize(2)),
				outs:    nil,
			},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			got := tc.a.equal(tc.b)

			if tc.expected != got {
				t.Fatal("expected", tc.expected, ",got", got)
			}
		})
	}
}

func TestHaveOut(t *testing.T) {
	tests := []struct {
		tag  string
		game gameController
		want bool
	}{
		{
			tag: "Have white out in white turn",
			game: gameController{
				turn: 1,
				outs: []*entity.Piece{testWhitePiece, testBlackPiece},
			},
			want: true,
		},
		{
			tag: "Have black out in white turn",
			game: gameController{
				turn: 2,
				outs: []*entity.Piece{testWhitePiece},
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			got := tc.game.HaveOut()
			if tc.want != got {
				t.Fatal("expected", tc.want, ",but got", got)
			}
		})
	}
}

func TestBringOut(t *testing.T) {
	tests := []struct {
		tag      string
		game     *gameController
		house    int
		wantErr  error
		wantGame *gameController
	}{
		{
			tag: "nothing out",
			game: &gameController{
				outs: nil,
			},
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "can't put piece",
			game: &gameController{
				turn: 1,
				outs: []*entity.Piece{testWhitePiece},
				board: board.New(
					board.WithSize(10),
					board.Put(2, []*entity.Piece{testBlackPiece, testBlackPiece}),
				),
			},
			house:   2,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "valid",
			game: &gameController{
				turn: 1,
				outs: []*entity.Piece{testWhitePiece},
				board: board.New(
					board.WithSize(10),
					board.Put(2, []*entity.Piece{testBlackPiece}),
				),
			},
			house:   2,
			wantErr: nil,
			wantGame: &gameController{
				turn: 1,
				outs: []*entity.Piece{testBlackPiece},
				board: board.New(
					board.WithSize(10),
					board.Put(2, []*entity.Piece{testWhitePiece}),
				),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.game.BringOut(tc.house)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected [%s] but got [%s]", tc.wantErr, err)
			}

			if tc.wantGame != nil && !tc.wantGame.equal(tc.game) {
				t.Fatalf("expected [%v] but got [%v]", tc.wantGame, tc.game)
			}
		})
	}
}
