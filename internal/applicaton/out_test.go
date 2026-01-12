package applicaton

import "testing"

func TestOut(t *testing.T) {
	tests := []struct {
		tag            string
		gameController *gameController
		from           int
		wantErr        error
		checkDice      bool
		wantGameStatus *gameStatus
	}{}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {

		})
	}
}
