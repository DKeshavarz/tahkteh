package command

import (
	"tahkteh/internal/applicaton/game"
	"tahkteh/internal/entity"
	"tahkteh/pkg/helper"
	"tahkteh/pkg/stderr"
)

type MoveCommand struct {
	game     game.GameController
	from, to int
}

func MoveCmd(g game.GameController, from, to int) Command {
	return &MoveCommand{
		game: g,
		from: from,
		to:   to,
	}
}

func (m *MoveCommand) Execute() error {
	if m.game.HaveOut() {
		return stderr.InvalidReq("put your piece in first")
	}
	color := m.game.CurrentColor()
	if (color == entity.Black && m.from >= m.to) || (color == entity.White && m.from <= m.to) {
		return stderr.InvalidReq("you are moving in opposite direction")
	}

	dice := helper.Abs(m.from - m.to)
	if exist := m.game.HaveMove(dice); !exist {
		return stderr.InvalidReq("play acording to dice!")
	}
	
	piece , err := m.game.Pick(m.from)
	if err != nil {
		return err
	}

	if err := m.game.Put(m.to, piece); err != nil {
		m.game.Put(m.from, piece)
		return err
	}
	
	return nil
}
