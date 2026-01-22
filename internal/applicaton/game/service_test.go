package game

import (
	"tahkteh/internal/entity"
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
			tag: "Have dice",
			service: &gameController{moves: []int{1,2}},
			number: 2,
			expected: true,
		},
		{
			tag: "Do not have dice",
			service: &gameController{moves: []int{1,2}},
			number: 5,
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
