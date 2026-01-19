package delivery

import (
	"errors"
	"fmt"
	app "tahkteh/internal/applicaton/game"
	"tahkteh/internal/delivery/viewer"
	"tahkteh/pkg/shell"
)

type handler struct {
	game   app.GameController
	viewer viewer.Board
}

func newHandler(gc app.GameController) *handler {
	return &handler{
		game:   gc,
		viewer: viewer.NewBoard(),
	}
}

func Start(gc app.GameController) error {
	terminal := shell.New()

	handler := newHandler(gc)
	terminal.On("start", handler.Start)
	terminal.On("s", handler.Start)

	terminal.On("move", handler.Move)
	terminal.On("m", handler.Move)

	terminal.On("in", handler.in)

	terminal.On("out", handler.out)
	terminal.On("o", handler.out)

	terminal.On("inch", handler.increaseHight)
	terminal.On("dech", handler.decreaseHight)
	terminal.On("incw", handler.increaseWidth)
	terminal.On("decw", handler.decreaseWidth)


	subChan := gc.Subscribe()
	go func ()  {
		for status := range subChan {
			msg := handler.show(status)
			formatedMsg := fmt.Sprintf("\n%s\n", msg)
			terminal.Show(formatedMsg)
		}
	}()
	
	return terminal.Start()
}

var (
	ErrInvalidArgs = errors.New("wrong argument, use `help` for more in formation")
)

// ------------------ helpers -----------------
func (h *handler) show(gameStatus *app.GameStatus) (res string) {
	res += fmt.Sprintf("This is player [%d] Turn\n\n", gameStatus.Turn)

	res += "The remaning moves are ->"
	for _, val := range gameStatus.Dices {
		res += fmt.Sprintf(" %d", val)
	}
	res += "\n\n"

	res += h.viewer.Show(gameStatus.Board)
	return res
}
