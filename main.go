package main

import (
	app "tahkteh/internal/applicaton"
	"tahkteh/internal/delivery"
)

func main() {
	gc := app.New()
	delivery.Start(gc)
}
