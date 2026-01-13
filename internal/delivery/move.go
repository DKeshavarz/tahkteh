package delivery

import (
	"fmt"
	"strconv"
	"tahkteh/pkg/shell"
)

// move house1 hous2
func (h *handler) Move(c shell.Context) error {
	args := c.Args()[1:]
	if len(args) != 2 {
		return ErrInvalidArgs
	}

	from, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}

	to, err := strconv.Atoi(args[1])
	if err != nil {
		return err
	}

	gameStatus, err := h.game.Move(from, to)
	if err != nil {
		return err
	}
	msg := h.show(gameStatus)
	return c.SetMessage(fmt.Sprintf("\n%s\n", msg))
}
