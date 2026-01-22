package command

import (
	"tahkteh/internal/applicaton/game"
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
	// color := m.game.CurrentColor()
	// if (color == entity.Black && m.from >= m.to) || (color == entity.White && m.from <= m.to) {
	// 	return fmt.Errorf("[%w] you are moving in opposite direction", game.ErrInvalidRequest)
	// }
	// dice := helper.Abs(m.from - m.to)
	// if exist := m.game.HaveMove(dice); !exist {
	// 	return fmt.Errorf("[%wplay acording to dice!", game.ErrInvalidRequest)
	// }
	_, err := m.game.Move(m.from, m.to)
	return err
}
