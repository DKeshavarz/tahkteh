package entity_test

import (
	"errors"
	"tahkteh/internal/entity"
	"testing"
)

func TestNewDice(t *testing.T) {
	tests := []struct {
		tag  string
		high int
		low  int
		want error
	}{
		{
			tag:  "low bigger than high",
			high: 1,
			low:  6,
			want: entity.ErrInvlidArgument,
		},
		{
			tag:  "negetive number",
			high: 6,
			low:  -1,
			want: entity.ErrInvlidArgument,
		},
		{
			tag:  "valid dice",
			high: 6,
			low:  1,
			want: nil,
		},
	}

	for _, tc := range tests {
		_, err := entity.NewDice(tc.low, tc.high)

		if tc.want != nil {
			if !errors.Is(err, entity.ErrInvlidArgument) {
				t.Fatalf("expected error be [%s] but get [%s]",
					entity.ErrInvlidArgument, err.Error())
			}
		}

	}
}
func TestRollDice(t *testing.T) {
	tests := []struct {
		tag  string
		high int
		low  int
	}{
		{
			tag:  "From 1 to 1",
			high: 1,
			low:  1,
		},
		{
			tag:  "From 1 to 6",
			high: 6,
			low:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			dice, err := entity.NewDice(tc.low, tc.high)

			if err != nil {
				t.Fatalf("expected error be nil but get %s",
					err.Error())
			}
			arr := make([]bool, tc.high-tc.low+1)
			for range 1000 {
				num := dice.Roll()
				if tc.low <= num && num <= tc.high {
					arr[num-tc.low] = true
				} else {
					t.Fatalf("expected number between %d and %d but get %d",
						tc.low, tc.high, num)
				}
			}

			for i := range arr {
				if !arr[i] {
					t.Fatalf("expected to visit number[%d]", tc.low+i)
				}
			}
		})
	}
}
