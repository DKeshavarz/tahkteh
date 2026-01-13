package delivery

import (
	"fmt"
	"slices"
	"strconv"
	"tahkteh/internal/applicaton"
	"tahkteh/internal/entity"
	"tahkteh/pkg/shell"
)

// start name1 name2
func (h *handler) Start(c shell.Context) error {
	args := c.Args()[1:]

	if len(args) > 2 {
		return ErrInvalidArgs
	}
	player1, player2 := "Player 1", "Player 2"

	if len(args) >= 1 {
		player1 = args[0]
	}

	if len(args) >= 2 {
		player1 = args[1]
	}

	gameStatus, err := h.game.RegisterPlayer(player1, player2)
	if err != nil {
		return err
	}

	msg := show(gameStatus)
	return c.SetMessage(msg)
}

func show(gameStatus *applicaton.GameStatus) (res string) {
	res += fmt.Sprintf("This is player [%d] Turn\n\n", gameStatus.Turn)

	res += "The remaning moves are ->"
	for _, val := range gameStatus.Dices {
		res += fmt.Sprintf(" %d", val)
	}
	res += "\n\n"
	res += ShowBoad(gameStatus.Board)
	return res
}

func ShowBoad(board [][]*entity.Piece) (res string) {
	const (
		houseSize = 5
		pageSize  = 6
		high      = 17
		width     = pageSize * 2
	)

	arr := make([][][]byte, high)
	for i := range high {

		arr[i] = make([][]byte, width)
		for j := range arr[i] {
			arr[i][j] = make([]byte, houseSize)

			for k := range arr[i][j] {
				arr[i][j][k] = ' '
			}
		}
	}

	for house := range width {
		for cnt := range board[house] {
			arr[high-cnt-1][width-house-1][houseSize/2] = 'O'
		}
	}

	for house := width; house < 2* width; house++ {
		for cnt := range board[house] {
			arr[cnt][house- width][houseSize/2] = 'O'
		}
	}

	var numUp [][]byte
	var numDown [][]byte
	var diff [][]byte
	var tmp []byte
	for range houseSize {
		tmp = append(tmp, '-')
	}
	for i := range width {
		numUp = append(numUp, int2byte(width + i, houseSize))
		diff = append(diff, tmp)
		numDown = append(numDown, int2byte(width - i - 1, houseSize))
	}

	arr = slices.Concat([][][]byte{numUp, diff}, arr, [][][]byte{diff, numDown})

	seprator := make([]byte, houseSize)
	seprator[0] = '|'
	seprator[len(seprator)-1] = '|'
	for i := 1; i < len(seprator)-1; i++ {
		seprator[i] = '*'
	}
	for i := range arr {
		arr[i] = slices.Concat(arr[i][:pageSize], [][]byte{seprator}, arr[i][pageSize:])
	}
	for i := range arr {
		for j := range arr[i] {
			res += string(arr[i][j])
		}
		res += "\n"
	}
	return res
}

func int2byte(num, size int) (res []byte) {
	numStr := strconv.Itoa(num)

	for len(res) < size {
		res = append(res, ' ')
	}

	for i, j := size / 2,  0; i < len(res) && j < len(numStr); i++ {
		res[i] = numStr[j]
		j++
	}
	return
}
