package delivery

import (
	"errors"
	app "tahkteh/internal/applicaton"
	"tahkteh/pkg/shell"
)

type handler struct {
	game app.GameController
	viewer *boardViewer
}

func newHandler(gc app.GameController) *handler {
	return &handler{
		game: gc,
		viewer: NewBoardViewer(),
	}
}

func Start(gc app.GameController) error {
	terminal := shell.New()

	handler := newHandler(gc)
	terminal.On("start", handler.Start)
	terminal.On("s", handler.Start)

	terminal.On("move", handler.Move)
	terminal.On("m", handler.Move)

	return terminal.Start()
}

var (
	ErrInvalidArgs = errors.New("wrong argument, use `help` for more in formation")
)
