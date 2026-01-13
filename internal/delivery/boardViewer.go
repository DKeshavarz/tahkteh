package delivery

import (
	"slices"
	"strconv"
	"tahkteh/internal/entity"
)

type boardViewer struct {
	board     [][]*entity.Piece
	houseSize int
	pageSize  int
	high      int
	width     int
	palet     [][][]byte
}

func NewBoardViewer() *boardViewer {
	pageSize := 6
	return &boardViewer{
		board:     nil,
		houseSize: 5,
		pageSize:  pageSize,
		high:      17,
		width:     pageSize * 2,
	}
}

func (b *boardViewer) SetBoard(board [][]*entity.Piece) {
	b.board = board
}

func (b *boardViewer) Show() (res string) {
	//TODO: what shoud i do about fuking side effect ?
	b.createPalet()

	b.PutPieces()

	b.createMargin()

	b.sepratePages()

	return b.String()
}

func (b *boardViewer) createPalet() {
	arr := make([][][]byte, b.high)
	for i := range b.high {

		arr[i] = make([][]byte, b.width)
		for j := range arr[i] {
			arr[i][j] = make([]byte, b.houseSize)

			for k := range arr[i][j] {
				arr[i][j][k] = ' '
			}
		}
	}

	b.palet = arr
}

func (b *boardViewer) PutPieces() {
	for house := range b.width {
		for cnt := range b.board[house] {
			b.palet[b.high-cnt-1][b.width-house-1][b.houseSize/2] = 'O'
		}
	}

	for house := b.width; house < 2*b.width; house++ {
		for cnt := range b.board[house] {
			b.palet[cnt][house-b.width][b.houseSize/2] = 'O'
		}
	}
}

func (b *boardViewer) createMargin() {
	var numUp, numDown, diff [][]byte
	var tmp []byte

	for range b.houseSize {
		tmp = append(tmp, '-')
	}

	for i := range b.width {
		numUp = append(numUp, int2byte(b.width+i, b.houseSize))
		diff = append(diff, tmp)
		numDown = append(numDown, int2byte(b.width-i-1, b.houseSize))
	}

	b.palet = slices.Concat([][][]byte{numUp, diff}, b.palet, [][][]byte{diff, numDown})
}

func (b *boardViewer) sepratePages() {
	seprator := make([]byte, b.houseSize)
	seprator[0] = '|'
	seprator[len(seprator)-1] = '|'
	for i := 1; i < len(seprator)-1; i++ {
		seprator[i] = '*'
	}
	for i := range b.palet {
		b.palet[i] = slices.Concat(b.palet[i][:b.pageSize], [][]byte{seprator}, b.palet[i][b.pageSize:])
	}
}

func (b *boardViewer) String() (res string) {
	for i := range b.palet {
		for j := range b.palet[i] {
			res += string(b.palet[i][j])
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

	for i, j := size/2, 0; i < len(res) && j < len(numStr); i++ {
		res[i] = numStr[j]
		j++
	}
	return
}
