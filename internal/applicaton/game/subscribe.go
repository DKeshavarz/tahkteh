package game

func (g *gameController) Subscribe() <-chan *GameStatus {
	ch := make(chan *GameStatus)
	g.subscribers = append(g.subscribers, ch)
	return ch
}

func (g *gameController) Publish(gameStatus *GameStatus) {
	for _, sub := range g.subscribers {
		sub <- gameStatus
	}
}