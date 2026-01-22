package command

// import (
// 	"errors"
// 	"tahkteh/internal/applicaton/game"
// 	"tahkteh/internal/entity"
// 	"testing"
// )

// func TestMoveCmd(t *testing.T) {
// 	tests := []struct {
// 		tag        string
// 		controller game.GameController
// 		from, to   int
// 		expectedErr error
// 		// expectedCtlr
// 	}{
// 		{
// 			tag: "White move oposited direction",
// 			controller: &mockGameController{colorTurn: entity.White},
// 			from: 5,
// 			to: 6,
// 			expectedErr: game.ErrInvalidRequest,
// 		},
// 		{
// 			tag: "Black move oposited direction",
// 			controller: &mockGameController{colorTurn: entity.Black},
// 			from: 18,
// 			to: 17,
// 			expectedErr: game.ErrInvalidRequest,
// 		},
// 		{
// 			tag: "Move without dice",
// 			controller: &mockGameController{colorTurn: entity.Black},
// 			from: 18,
// 			to: 19,
// 			expectedErr: game.ErrInvalidRequest,
// 		},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.tag, func(t *testing.T) {
// 			cmd := MoveCmd(tc.controller, tc.from, tc.to)
// 			err := cmd.Execute()

// 			if tc.expectedErr != nil {
// 				if !errors.Is(err, tc.expectedErr) {
// 					t.Fatalf("expected [%s] but got [%s]", tc.expectedErr, err)
// 				}
// 			}
// 		})
// 	}
// }
