package delivery

import (
	"fmt"
	"tahkteh/internal/applicaton"
	"tahkteh/pkg/shell"
)

// start name1 name2
func (h *handler) Start(c shell.Context) error {
	args := c.Args()[1:]

	if len(args) > 2 {
		return ErrInvalidArgs
	}
	player1, player2 := "Player 1", "Player 2"

	if len(args) >= 1 {
		player1 = args[0]
	}

	if len(args) >= 2 {
		player1 = args[1]
	}

	gameStatus, err := h.game.RegisterPlayer(player1, player2)
	if err != nil {
		return err
	}

	msg := h.show(gameStatus)
	return c.SetMessage(msg)
}

func (h *handler)show(gameStatus *applicaton.GameStatus) (res string) {
	res += fmt.Sprintf("This is player [%d] Turn\n\n", gameStatus.Turn)

	res += "The remaning moves are ->"
	for _, val := range gameStatus.Dices {
		res += fmt.Sprintf(" %d", val)
	}
	res += "\n\n"
	h.viewer.SetBoard(gameStatus.Board)
	res += h.viewer.Show()
	return res
}
