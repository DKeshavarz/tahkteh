package main

import (
	app "tahkteh/internal/applicaton/game"
	"tahkteh/internal/delivery"
)

func main() {
	gc := app.New()
	delivery.Start(gc)
}
