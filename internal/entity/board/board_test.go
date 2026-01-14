package board

import (
	"errors"
	"fmt"
	"tahkteh/internal/entity"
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
			wantErr: entity.ErrInvlidArgument,
		},
		{
			tag:       "invalid white home",
			size:      2,
			whiteHome: []int{5},
			wantErr:   entity.ErrInvlidArgument,
		},
		{
			tag:       "invalid black home",
			size:      2,
			blackHome: []int{5},
			wantErr:   entity.ErrInvlidArgument,
		},
		{
			tag:       "valid board",
			size:      5,
			whiteHome: []int{0},
			blackHome: []int{4},
			wantBoard: &Board{
				size:      5,
				places:    make([][]*entity.Piece, 5),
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



func TestPut_diferentColorsHit(t *testing.T) {
	blackPiece, err := entity.NewPiece(entity.Black)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	whitePiece, err := entity.NewPiece(entity.White)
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
