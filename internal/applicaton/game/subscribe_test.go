package game

import (
	"tahkteh/internal/entity/board"
	"testing"
)

func TestPubSub_OneUser(t *testing.T) {
	service := New(aiAgent)
	ch := service.Subscribe()

	if ch == nil {
		t.Fatal("expected chanel to not be nil")
	}
	messages := []*GameStatus{
		{
			Turn:  1,
			Dices: []int{1},
			Board: nil,
		},
	}

	go func() {
		gc := service.(*gameController)
		for i := range messages {
			gc.publish(messages[i])
		}
	}()

	checkDice := true
	for i := range messages {
		message := <-ch
		if !isEqualGameStatus(message, messages[i], checkDice) {
			t.Fatalf("expected to be [%v] but got [%v]", messages[i], message)
		}
	}
}

func TestPubSub_ManyUser(t *testing.T) {
	const numberOfSubscribers = 3
	service := New(aiAgent)
	board, err := board.NewBoard(5, nil, []int{1, 2})
	if err != nil {
		t.Fatal("expected error be nil")
	}

	
	ch := make([]<-chan *GameStatus, numberOfSubscribers)
	for i := range ch {
		ch[i] = service.Subscribe()

		if ch[i] == nil {
			t.Fatal("expected chanel to not be nil")
		}
	}

	messages := []*GameStatus{
		{Turn: 1, Dices: []int{1}, Board: nil},
		{Turn: 2, Dices: []int{1, 5}, Board: board.Board()},
		{Turn: 1, Dices: []int{2, 2, 2}, Board: defaultBoard().Board()},
	}

	go func() {
		gc := service.(*gameController)
		for i := range messages {
			gc.publish(messages[i])
		}
	}()

	checkDice := true
	for i := range messages {
		for j := range ch {
			message := <-ch[j]
			if !isEqualGameStatus(message, messages[i], checkDice) {
				t.Fatalf("expected to be [%v] but got [%v]", messages[i], message)
			}
		}
	}
}
