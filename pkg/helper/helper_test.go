package helper

import (
	"tahkteh/internal/entity"
	"testing"
)

func TestIsEqualSlice(t *testing.T) {
	test := []struct {
		tag     string
		a, b    []int
		expeted bool
	}{
		{
			tag:     "Different by size",
			a:       []int{1},
			b:       []int{1, 2},
			expeted: false,
		},
		{
			tag:     "Different by element",
			a:       []int{1, 3},
			b:       []int{1, 2},
			expeted: false,
		},
		{
			tag:     "Different by nil",
			a:       nil,
			b:       []int{1, 2},
			expeted: false,
		},
		{
			tag:     "Equal",
			a:       []int{1, 2},
			b:       []int{1, 2},
			expeted: true,
		},
	}

	for _, tc := range test {
		t.Run(tc.tag, func(t *testing.T) {
			got := IsEqualSlice(tc.a, tc.b)
			if got != tc.expeted {
				t.Fatal("expected ", tc.expeted, " but got ", got)
			}
		})
	}
}

func TestIsEqualBoards(t *testing.T) {
	whitePiece1, _ := entity.NewPiece(entity.White)
	whitePiece2, _ := entity.NewPiece(entity.White)
	blackPiece1, _ := entity.NewPiece(entity.Black)
	blackPiece2, _ := entity.NewPiece(entity.Black)
	test := []struct {
		tag     string
		a, b    [][]*entity.Piece
		expeted bool
	}{
		{
			tag: "Different board size",
			a: [][]*entity.Piece{
				{}, {},
			},
			b: [][]*entity.Piece{
				{}, {}, {},
			},
			expeted: false,
		},
		{
			tag: "Different board stacks",
			a: [][]*entity.Piece{
				{}, {}, {whitePiece1},
			},
			b: [][]*entity.Piece{
				{}, {}, {whitePiece1, whitePiece1},
			},
			expeted: false,
		},
		{
			tag: "Different on color",
			a: [][]*entity.Piece{
				{}, {}, {whitePiece1, blackPiece1},
			},
			b: [][]*entity.Piece{
				{}, {}, {whitePiece1, whitePiece1},
			},
			expeted: false,
		},
		{
			tag: "Eqaul",
			a: [][]*entity.Piece{
				{}, {}, {whitePiece1, blackPiece1},
			},
			b: [][]*entity.Piece{
				{}, {}, {whitePiece2, blackPiece2},
			},
			expeted: true,
		},
	}

	for _, tc := range test {
		t.Run(tc.tag, func(t *testing.T) {
			got := IsEqualBoards(tc.a, tc.b)
			if got != tc.expeted {
				t.Fatal("expected ", tc.expeted, " but got ", got)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	test := []struct {
		tag      string
		input    int
		expected int
	}{
		{
			tag: "Positive number",
			input: 12,
			expected: 12,
		},
		{
			tag: "Negetive number",
			input: -7,
			expected: 7,
		},
	}

	for _, tc := range test {
		t.Run(tc.tag, func(t *testing.T) {
			got := Abs(tc.input)
			if got != tc.expected {
				t.Fatal("expected ", tc.expected, " but got ", got)
			}
		})
	}
}
