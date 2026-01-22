package command

import (
	"tahkteh/internal/applicaton/game"
)

type InCommand struct {
	game game.GameController
	to   int
}

func InCmd(g game.GameController, to int) Command {
	return &MoveCommand{
		game: g,
		to:   to,
	}
}

func (cmd *InCommand) Execute() error {
	_, err := cmd.game.In(cmd.to)
	return err
}
