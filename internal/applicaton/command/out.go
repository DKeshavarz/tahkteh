package command

import (
	"tahkteh/internal/applicaton/game"
)

type OutCommand struct {
	game game.GameController
	from int
}

func OutCmd(g game.GameController, from int) Command {
	return &MoveCommand{
		game: g,
		from: from,
	}
}

func (cmd *OutCommand) Execute() error {
	_, err := cmd.game.In(cmd.from)
	return err
}
