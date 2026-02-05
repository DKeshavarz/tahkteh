package command

import (
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
)

type mockGameController struct {
	colorTurn entity.Color
	haveDice  bool
	putErr    error

	pickPiece *entity.Piece
	pickErr   error

	haveOut bool
	bringOut error
}

func (m *mockGameController) RegisterPlayer(player1, player2 string) (*game.GameStatus, error) {
	return nil, nil
}
func (m *mockGameController) RegisterWithAI(playerName string) (*game.GameStatus, error) {
	return nil, nil
}






func (m *mockGameController) CurrentColor() entity.Color {return m.colorTurn}
func (m *mockGameController) HaveMove(number int) bool {return m.haveDice}
func (m *mockGameController) ConsumeMove(num int) {}

func (m *mockGameController) Subscribe() <-chan *game.GameStatus {return nil}
func (m *mockGameController) Publish(gameStatus *game.GameStatus) {}

func (m *mockGameController) Put(place int, piece *entity.Piece) error {return m.putErr}
func (m *mockGameController) Pick(place int) (*entity.Piece, error) {return m.pickPiece, m.pickErr}
func (m *mockGameController) HaveOut() bool {return m.haveOut}
func (m *mockGameController) BringOut(house int) error {return m.bringOut}

func (m *mockGameController) Out(from int) (*game.GameStatus, error) {return nil, nil}
func (m *mockGameController) In(to int) (*game.GameStatus, error) {return nil, nil}
func (m *mockGameController) Move(from, to int) (*game.GameStatus, error) {return nil, nil}
