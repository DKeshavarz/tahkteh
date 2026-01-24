package game

import (
	"log"
	"slices"
	"tahkteh/internal/applicaton/agent"
	"tahkteh/internal/entity"
	"tahkteh/internal/entity/board"
	"tahkteh/pkg/stderr"
)

type gameController struct {
	turn        int
	players     []*entity.Player
	board       *board.Board
	outs        []*entity.Piece
	dice        *entity.Dice
	moves       []int
	ai          agent.Agent
	usingAgent  bool
	subscribers []chan<- *GameStatus
}

type GameStatus struct {
	Turn  int
	Dices []int
	Board [][]*entity.Piece
}

func New(ai agent.Agent, board *board.Board) GameController {
	dice, err := entity.NewDice(1, 6)
	if err != nil {
		log.Fatal(err)
	}
	if board == nil {
		board = defaultBoard()
	}

	return &gameController{
		turn:  1,
		dice:  dice,
		board: board,
		ai:    ai,
	}
}

// ------------- helper --------------------
func defaultBoard() *board.Board {
	board, err := board.NewBoard(4*6, []int{0, 1, 2, 3, 4, 5}, []int{18, 19, 20, 21, 22, 23})
	if err != nil {
		log.Fatal(err)
	}

	order := map[int]struct {
		count int
		color entity.Color
	}{
		0:  {2, entity.Black},
		5:  {5, entity.White},
		7:  {3, entity.White},
		11: {5, entity.Black},
		12: {5, entity.White},
		16: {3, entity.Black},
		18: {5, entity.Black},
		23: {2, entity.White},
	}

	for key, value := range order {
		for range value.count {
			p, err := entity.NewPiece(value.color)
			if err != nil {
				log.Fatal(err)
			}
			if err := board.Put(key, p); err != nil {
				log.Fatal(err)
			}
		}
	}
	return board
}

func (g *gameController) swithTurn() {
	g.turn = g.turn%2 + 1
	g.rollDices()
}

func (g *gameController) rollDices() {
	num1 := g.dice.Roll()
	num2 := g.dice.Roll()

	g.moves = nil
	g.moves = append(g.moves, num1, num2)
	if num1 == num2 {
		g.moves = append(g.moves, num1, num2)
	}
}

func (g *gameController) checkAllHome(home []int, color entity.Color) bool {
	board := g.board.Board()
	for i := range board {
		if slices.Contains(home, i) {
			continue
		}
		if len(board[i]) > 0 && board[i][0].Color() == color {
			return false
		}
	}
	return true
}

func (g *gameController) CurrentColor() entity.Color {
	if g.turn == 2 {
		return entity.Black
	}
	return entity.White
}

func (g *gameController) status() *GameStatus {
	return &GameStatus{
		Turn:  g.turn,
		Dices: g.moves,
		Board: g.board.Board(),
	}
}

func (g *gameController) HaveMove(number int) bool {
	return slices.Contains(g.moves, number)
}

// Just check imporant stuff
func (g *gameController) equal(game *gameController) bool {
	if g.turn != game.turn {
		return false
	}

	if !slices.Equal(g.players, game.players) {
		return false
	}

	if !g.board.Equal(game.board) {
		return false
	}

	if !slices.Equal(g.outs, game.outs) {
		return false
	}
	return true
}

func (g *gameController) HaveOut() bool {
	color := g.CurrentColor()
	for _, val := range g.outs {
		if val.Color() == color {
			return true
		}
	}
	return false
}
func (g *gameController) BringOut(house int) error {
	color := g.CurrentColor()
	pieceIndex := -1
	for i := range g.outs {
		if g.outs[i].Color() == color {
			pieceIndex = i
		}
	}

	if pieceIndex == -1 {
		return stderr.InvalidReq("you don't have any piece out")
	}

	if err := g.Put(house, g.outs[pieceIndex]); err != nil {
		return err
	}

	g.outs = append(g.outs[:pieceIndex], g.outs[pieceIndex+1:]...)
	return nil
}
func (g *gameController) ConsumeMove(num int){
	targetIndex := -1
	for i, val := range g.moves {
		if val == num {
			targetIndex = i
		}
	}

	if targetIndex == -1 {
		return
	}

	g.moves = append(g.moves[:targetIndex], g.moves[targetIndex+1:]...)
}
