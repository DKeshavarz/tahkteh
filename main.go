package main

import (
	"tahkteh/internal/applicaton/agent"
	app "tahkteh/internal/applicaton/game"
	"tahkteh/internal/delivery"
)

func main() {
	agent := agent.New()
	gc := app.New(agent, nil)
	delivery.Start(gc)
}
