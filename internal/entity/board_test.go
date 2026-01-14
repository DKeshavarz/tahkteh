package entity

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewBoard(t *testing.T) {
	tests := []struct {
		tag       string
		size      int
		whiteHome []int
		blackHome []int
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "invalid size",
			size:    0,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:       "invalid white home",
			size:      2,
			whiteHome: []int{5},
			wantErr:   ErrInvlidArgument,
		},
		{
			tag:       "invalid black home",
			size:      2,
			blackHome: []int{5},
			wantErr:   ErrInvlidArgument,
		},
		{
			tag:       "valid board",
			size:      5,
			whiteHome: []int{0},
			blackHome: []int{4},
			wantBoard: &Board{
				size:      5,
				places:    make([][]*Piece, 5),
				whiteHome: []int{0},
				blackHome: []int{4},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {

			board, err := NewBoard(tc.size, tc.whiteHome, tc.blackHome)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]",
						tc.wantErr, err)
				}
			} else {
				if !isEqualBoard(tc.wantBoard, board) {
					t.Fatalf("expected player be [%v] but get [%v]",
						tc.wantBoard, board)
				}
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]",
						err)
				}
			}
		})
	}
}

func TestPut_basic(t *testing.T) {
	tests := []struct {
		tag     string
		place   int
		piece   *Piece
		wantErr error
	}{
		{
			tag:     "negetive place",
			place:   -7,
			piece:   &Piece{Black},
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "more that board size",
			place:   100,
			piece:   &Piece{Black},
			wantErr: ErrInvlidArgument,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			b, err := NewBoard(20, nil, nil)
			if err != nil {
				t.Fatalf("expected err be nil but get [%s]", err)
			}
			err = b.Put(tc.place, tc.piece)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error be [%s] but get [%s]",
					tc.wantErr, err)
			}

		})
	}
}

func TestPut_diferentColorsHit(t *testing.T) {
	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	if len(b.blackOuts) != 1 && *b.blackOuts[0] == *blackPiece {
		t.Fatalf("expected black piece moved out but outs ar [%v]", b.blackOuts)
	}

	if len(b.places[0]) != 0 && *b.places[0][0] != *whitePiece {
		t.Fatal("expected white piece in place but not!")
	}
}

func TestPut_differntColorNotStack(t *testing.T) {
	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece1, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece2, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece1)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece2)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if !errors.Is(err, ErrInvliadRequest) {
		t.Fatalf("expected err be [%s]  but get [%s]", ErrInvliadRequest, err)
	}
}

func TestMove(t *testing.T) {
	board, err := NewBoard(5, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(1, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag       string
		from, to  int
		color     Color
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "invalid source",
			from:    -1,
			to:      5,
			color:   White,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "invalid destiation",
			from:    1,
			to:      50,
			color:   White,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "Empty house",
			from:    3,
			to:      4,
			color:   White,
			wantErr: ErrInvliadRequest,
		},
		{
			tag:     "Invalid colors stacking",
			from:    1,
			to:      0,
			color:   White,
			wantErr: ErrInvliadRequest,
		},
		{
			tag:     "Invalid color as argument",
			from:    1,
			to:      2,
			color:   "blue",
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "Invalid colors moving",
			from:    1,
			to:      2,
			color:   Black,
			wantErr: ErrInvliadRequest,
		},
		{
			tag:   "valid move whitout hiting",
			from:  1,
			to:    2,
			color: White,
			wantBoard: &Board{
				size: 5,
				places: [][]*Piece{
					{blackPiece, blackPiece}, {}, {whitePiece}, {}, {},
				},
			},
		},
		{
			tag:   "valid move whit hiting",
			from:  0,
			to:    2,
			color: Black,
			wantBoard: &Board{
				size: 5,
				places: [][]*Piece{
					{blackPiece}, {}, {blackPiece}, {}, {},
				},
				whiteOuts: []*Piece{whitePiece},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := board.Move(tc.from, tc.to, tc.color)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]", ErrInvliadRequest, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}

				if !isEqualBoard(tc.wantBoard, board) {
					t.Fatalf("expected err [%v] nil but get \n[%v]", tc.wantBoard, board)
				}
			}
		})
	}

}

func TestOut(t *testing.T) {
	board, err := NewBoard(3, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(0, blackPiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = board.Put(1, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag       string
		from      int
		color     Color
		wantErr   error
		wantBoard *Board
	}{
		{
			tag:     "Invalid house",
			from:    21,
			color:   White,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "Invalid house (board size)",
			from:    3,
			color:   White,
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "Wrong color argument",
			from:    0,
			color:   "some randon color",
			wantErr: ErrInvlidArgument,
		},
		{
			tag:     "Empty house",
			from:    2,
			color:   White,
			wantErr: ErrInvliadRequest,
		},
		{
			tag:     "Wrong color argument",
			from:    0,
			color:   "some randon color",
			wantErr: ErrInvlidArgument,
		},
		{
			tag:   "Valid out white",
			from:  1,
			color: White,
			wantBoard: &Board{
				size: 3,
				places: [][]*Piece{
					{blackPiece}, {}, {},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := board.Out(tc.from, tc.color)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error be [%s] but get [%s]", ErrInvliadRequest, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected err be nil but get [%s]", err)
				}

				if !isEqualBoard(tc.wantBoard, board) {
					t.Fatalf("expected err [%v] nil but get \n[%v]", tc.wantBoard, board)
				}
			}
		})
	}
}

func TestValidPlace(t *testing.T) {
	board, err := NewBoard(3, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag      string
		house    int
		expected bool
	}{
		{
			tag:      "Negetive",
			house:    -1,
			expected: false,
		},
		{
			tag:      "Zero",
			house:    0,
			expected: true,
		},
		{
			tag:      "Board size",
			house:    3,
			expected: false,
		},
		{
			tag:      "valid",
			house:    2,
			expected: true,
		},
	}

	for _, tc := range tests {
		got := board.validPlace(tc.house)
		if tc.expected != got {
			t.Fatal("expected ", tc.expected, " but get ", got)
		}
	}
}

func TestHaveOut(t *testing.T) {
	blackPiece, err := NewPiece(Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := NewPiece(White)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	tests := []struct {
		tag      string
		board    *Board
		color    Color
		expected bool
	}{
		{
			tag: "Have white out",
			board: &Board{
				whiteOuts: []*Piece{whitePiece},
			},
			color: White,
			expected: true,
		},
		{
			tag: "No white out",
			board: &Board{
				blackOuts: []*Piece{blackPiece},
			},
			color: White,
			expected: false,
		},
		{
			tag: "Have black",
			board: &Board{
				blackOuts: []*Piece{blackPiece},
			},
			color: Black,
			expected: true,
		},
	}

	for _, tc := range tests {
		got := tc.board.HaveOut(tc.color)
		if tc.expected != got {
			t.Fatal("expected ", tc.expected, " but get ", got)
		}
	}
}

// -------- helper -------------
func isEqualBoard(a, b *Board) bool {
	if a == nil || b == nil {
		return false
	}

	if a.size != b.size {
		return false
	}

	for i := range a.size {
		if len(a.places[i]) != len(b.places[i]) {
			return false
		}
		for j := range a.places[i] {
			if a.places[i][j] != b.places[i][j] {
				fmt.Println("differnt")
				return false
			}
		}
	}

	if equal := isEqualSlice(a.whiteHome, b.whiteHome); !equal {
		return false
	}

	if equal := isEqualSlice(a.blackHome, b.blackHome); !equal {
		return false
	}
	return true
}

func isEqualSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
