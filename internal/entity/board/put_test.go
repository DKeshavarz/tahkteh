package board

import (
	"errors"
	"tahkteh/internal/entity"
	"tahkteh/pkg/stderr"
	"testing"
)

func TestPut_basic(t *testing.T) {
	tests := []struct {
		tag     string
		place   int
		piece   *entity.Piece
		wantErr error
	}{
		{
			tag:     "negetive place",
			place:   -7,
			piece:   blackPiece,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag:     "more that board size",
			place:   100,
			piece:   blackPiece,
			wantErr: stderr.ErrInvalidArgument,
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

func TestPut_differntColorNotStack(t *testing.T) {
	b, err := NewBoard(20, nil, nil)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, whitePiece)
	if err != nil {
		t.Fatalf("expected err be nil but get [%s]", err)
	}

	err = b.Put(0, blackPiece)
	if !errors.Is(err, stderr.ErrInvalidRequest) {
		t.Fatalf("expected err be [%s]  but get [%s]", stderr.ErrInvalidRequest, err)
	}
}

func TestPut_diferentColorsHit(t *testing.T) {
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

func TestPick(t *testing.T) {
	tests := []struct {
		tag     string
		board   Board
		house   int
		wantErr error
		picece  *entity.Piece
		wantBoard Board
	}{
		{
			tag: "Invalid house",
			board: Board{
				size: 2,
				places: [][]*entity.Piece{
					{}, {},
				},
			},
			house: 2,
			wantErr: stderr.ErrInvalidArgument,
		},
		{
			tag: "Empty house",
			board: Board{
				size: 2,
				places: [][]*entity.Piece{
					{}, {},
				},
			},
			house: 1,
			wantErr: stderr.ErrInvalidRequest,
		},
		{
			tag: "valid pick",
			board: Board{
				size: 2,
				places: [][]*entity.Piece{
					{whitePiece}, {},
				},
			},
			house: 0,
			picece: whitePiece,
			wantBoard: Board{
				size: 2,
				places: [][]*entity.Piece{
					{}, {},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			picece, err := tc.board.Pick(tc.house)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s], but got [%s]", tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected nil, but got [%s]", err)
				}
				
				if picece == nil || *(tc.picece) != *(picece) {
					t.Fatalf("expected [%v], but got [%v]", tc.picece, picece)
				}

				if !isEqualBoard(&tc.board, &tc.wantBoard) {
					t.Fatalf("expected [%v], but got [%v]", tc.wantBoard, tc.board)
				}
			}
		})
	}
}
