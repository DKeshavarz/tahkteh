package game

import "testing"

func TestPut(t *testing.T) {
	tests := []struct{
		tag string
	}{}

	for _, tc := range tests{
		t.Run(tc.tag, func(t *testing.T) {
			t.Fatal("complete me")
		})
	}

}
