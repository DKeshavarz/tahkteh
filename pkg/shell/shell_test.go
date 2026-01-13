package shell

import (
	"errors"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		tag            string
		input          string
		expectedOutput []string
	}{
		{
			tag:            "Two word",
			input:          "ali reza",
			expectedOutput: []string{"ali", "reza"},
		},
		{
			tag:            "Three word with spaces",
			input:          "ali     reza   3      ",
			expectedOutput: []string{"ali", "reza", "3"},
		},
		{
			tag:            "Many word with spaces",
			input:          "aLi      rezA         3",
			expectedOutput: []string{"aLi", "rezA", "3"},
		},
	}

	shell := &shell{}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			out := shell.tokenize(tc.input)

			if !isEqualSlice(out, tc.expectedOutput) {
				t.Fatalf("expected [%v] but got [%v]", tc.expectedOutput, out)
			}
		})
	}
}

func TestExe(t *testing.T) {
	tests := []struct {
		tag     string
		shell   *shell
		context *Context
		wantErr error
	}{
		{
			tag: "Command doesn't exist",
			shell: &shell{},
			context: nil, //TODO
			wantErr: ErrCammandNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.shell.exe(tc.context)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s] but got [%s]", tc.wantErr, err)
				}
			}
		})
	}
}

// -------------- helper -----------------

func isEqualSlice(a, b []string) bool {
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
