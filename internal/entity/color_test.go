package entity

import (
	"testing"
)

func TestColorValidate(t *testing.T) {
	tests := []struct {
		tag   string
		color Color
		want  bool
	}{
		{
			tag:   "Invalid color",
			color: "blue",
			want:  false,
		},
		{
			tag:   "Color Black",
			color: Black,
			want:  true,
		},
		{
			tag:   "Color White",
			color: White,
			want:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			resault := tc.color.Validate()
			if resault != tc.want {
				t.Fatal("expected to be ", tc.want, " but got ", resault)
			}
		})
	}
}
