package command

import (
	"slices"
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
)

type InCommand struct {
	game game.GameController
	to   int
}

var (
	blackHome  = []int{24, 23, 22, 21, 20, 19}
	whiteHomve = []int{0, 1, 2, 3, 4, 5}
)

func InCmd(g game.GameController, to int) Command {
	return &InCommand{
		game: g,
		to:   to,
	}
}

func (cmd *InCommand) Execute() error {
	if !cmd.game.HaveOut() {
		return stderr.InvalidReq("you don't have any pieces out!")
	}

	color := cmd.game.CurrentColor()
	if color == entity.Black && !slices.Contains(whiteHomve, cmd.to) ||
		color == entity.White && !slices.Contains(blackHome, cmd.to) {

		return stderr.InvalidReq("you can only sit on opponent home")
	}

	needDice := cmd.to + 1
	if color == entity.Black {
		needDice = 23 - cmd.to
	}

	if !cmd.game.HaveMove(needDice) {
		return stderr.InvalidReq("play according to dice")
	}

	if err := cmd.game.BringOut(cmd.to); err != nil {
		return err
	}

	return nil
}
