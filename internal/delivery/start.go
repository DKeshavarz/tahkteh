package delivery

import "tahkteh/pkg/shell"

func (h *handler) Start(c shell.Context) error{
	return c.SetMessage("game start")
}
