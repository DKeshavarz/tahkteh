package board

import (
	"tahkteh/internal/entity"
	"testing"
)

func TestValidPlace(t *testing.T) {
	board, err := NewBoard(3, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag      string
		house    int
		expected bool
	}{
		{
			tag:      "Negetive",
			house:    -1,
			expected: false,
		},
		{
			tag:      "Zero",
			house:    0,
			expected: true,
		},
		{
			tag:      "Board size",
			house:    3,
			expected: false,
		},
		{
			tag:      "valid",
			house:    2,
			expected: true,
		},
	}

	for _, tc := range tests {
		got := board.validPlace(tc.house)
		if tc.expected != got {
			t.Fatal("expected ", tc.expected, " but get ", got)
		}
	}
}

func TestHaveOut(t *testing.T) {
	blackPiece, err := entity.NewPiece(entity.Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := entity.NewPiece(entity.White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag      string
		board    *Board
		color    entity.Color
		expected bool
	}{
		{
			tag: "Have white out",
			board: &Board{
				whiteOuts: []*entity.Piece{whitePiece},
			},
			color:    entity.White,
			expected: true,
		},
		{
			tag: "No white out",
			board: &Board{
				blackOuts: []*entity.Piece{blackPiece},
			},
			color:    entity.White,
			expected: false,
		},
		{
			tag: "Have black",
			board: &Board{
				blackOuts: []*entity.Piece{blackPiece},
			},
			color:    entity.Black,
			expected: true,
		},
	}

	for _, tc := range tests {
		got := tc.board.HaveOut(tc.color)
		if tc.expected != got {
			t.Fatal("expected ", tc.expected, " but get ", got)
		}
	}
}
