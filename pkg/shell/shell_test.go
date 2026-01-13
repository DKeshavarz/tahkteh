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
	cutomErr := errors.New("custom err")

	tests := []struct {
		tag     string
		shell   *shell
		context Context
		wantErr error
		wantMsg string
	}{
		{
			tag:     "Command doesn't exist",
			shell:   &shell{commands: make(map[string]HandlerFunc)},
			context: NewContext([]string{"cd", ".."}),
			wantErr: ErrCammandNotFound,
		},
		{
			tag:     "Context with empty args",
			shell:   &shell{commands: make(map[string]HandlerFunc)},
			context: NewContext(nil),
			wantMsg: "",
		},
		{
			tag: "excute funtion with no args",
			shell: &shell{commands: map[string]HandlerFunc{
				"command1": func(c Context) error {
					return c.SetMessage("meow moew1")
				},
				"command2": func(c Context) error {
					return c.SetMessage("meow moew2")
				},
			}},
			context: NewContext([]string{"command1"}),
			wantMsg: "meow moew1",
		},
		{
			tag: "excute funtion with many args",
			shell: &shell{commands: map[string]HandlerFunc{
				"command1": func(c Context) error {
					return c.SetMessage("meow moew1")
				},
				"command2": func(c Context) error {
					return c.SetMessage("meow moew2")
				},
			}},
			context: NewContext([]string{"command2", "1", "2", "hh"}),
			wantMsg: "meow moew2",
		},
		{
			tag: "excute funtion with error",
			shell: &shell{commands: map[string]HandlerFunc{
				"command1": func(c Context) error {
					return cutomErr
				},
			}},
			context: NewContext([]string{"command1", "1", "2", "hh"}),
			wantErr: cutomErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.shell.exe(tc.context)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected [%s] but got [%s]", tc.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected nil but got [%s]", err)
				}

				if tc.context.Message() != tc.wantMsg {
					t.Fatalf("expected [%s] but got [%s]", tc.wantMsg, tc.context.Message())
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
