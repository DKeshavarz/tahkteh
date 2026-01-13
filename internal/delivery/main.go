package delivery

import (
	app "tahkteh/internal/applicaton"
	"tahkteh/pkg/shell"
)

type handler struct {
	game app.GameController
}

func newHandler(gc app.GameController) *handler {
	return &handler{
		game: gc,
	}
}

func Start(gc app.GameController) error {
	terminal := shell.New()

	handler := newHandler(gc)
	terminal.On("start", handler.Start)
	
	return terminal.Start()
}