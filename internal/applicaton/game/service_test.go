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
			tag: "White turn",
			service: &gameController{turn: 1},
			expectedColor: entity.White,
		},
		{
			tag: "Black turn",
			service: &gameController{turn: 2},
			expectedColor: entity.Black,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			color := tc.service.currentColor()
			if color != tc.expectedColor {
				t.Fatalf("expected [%s], but get [%s]", tc.expectedColor, color)
			}
		})
	}
}
