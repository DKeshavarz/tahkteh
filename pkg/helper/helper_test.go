package helper

import "testing"

func TestIsEqualSlice(t *testing.T) {
	test := []struct {
		tag     string
		a, b    []int
		expeted bool
	}{
		{
			tag: "Different by size",
			a: []int{1},
			b: []int{1, 2},
			expeted: false,
		},
		{
			tag: "Different by element",
			a: []int{1, 3},
			b: []int{1, 2},
			expeted: false,
		},
		{
			tag: "Different by nil",
			a: nil,
			b: []int{1, 2},
			expeted: false,
		},
		{
			tag: "Equal",
			a: []int{1, 2},
			b: []int{1, 2},
			expeted: true,
		},
	}

	for _, tc := range test {
		t.Run(tc.tag, func(t *testing.T) {
			got := IsEqualSlice(tc.a, tc.b)
			if got != tc.expeted {
				t.Fatal("expected ", tc.expeted, " but got ", got)
			}
		})
	}
}
