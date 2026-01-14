package applicaton

import "testing"

func TestIn(t *testing.T) {
	tests := []struct {
		tag            string
	}{
		{
			tag: "Add faking test",
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			t.Fatal("complete me")

		})
	}
}
