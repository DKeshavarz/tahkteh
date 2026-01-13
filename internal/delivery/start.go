package delivery

import (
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
