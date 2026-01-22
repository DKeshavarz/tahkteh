package command

import (
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
)

type mockGameController struct {
	colorTurn entity.Color
	haveDice  bool
}

func (m *mockGameController) RegisterPlayer(player1, player2 string) (*game.GameStatus, error) {
	return nil, nil
}
func (m *mockGameController) RegisterWithAI(playerName string) (*game.GameStatus, error) {
	return nil, nil
}
func (m *mockGameController) Subscribe() <-chan *game.GameStatus {
	return nil
}
func (m *mockGameController) Move(from, to int) (*game.GameStatus, error) {
	return nil, nil
}
func (m *mockGameController) Out(from int) (*game.GameStatus, error) {
	return nil, nil
}
func (m *mockGameController) In(to int) (*game.GameStatus, error) {
	return nil, nil
}

func (m *mockGameController) CurrentColor() entity.Color {
	return m.colorTurn
}

func (m *mockGameController) HaveMove(number int) bool {
	return m.haveDice
}
