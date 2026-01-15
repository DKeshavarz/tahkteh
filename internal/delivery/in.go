package delivery

import (
	"fmt"
	"strconv"
	"tahkteh/pkg/shell"
)

// in house
func (h *handler) in(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) != 1 {
		return ErrInvalidArgs
	}

	to, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}

	gameStatus, err := h.game.In(to)
	if err != nil {
		return err
	}
	msg := h.show(gameStatus)
	return c.SetMessage(fmt.Sprintf("\n%s\n", msg))
}
