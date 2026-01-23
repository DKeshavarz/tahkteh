package stderr

import (
	"errors"
	"testing"
)

func TestInvalidReq(t *testing.T) {
	tests := []struct {
		tag      string
		fn       func(msg string) error
		mainType error
		msg      string
	}{
		{
			tag: "Invalid request",
			fn:  InvalidReq,
			mainType: ErrInvalidRequest,
			msg: "test 1",
		},
		{
			tag: "Invalid argument",
			fn:  InvalidArg,
			mainType: ErrInvalidArgument,
			msg: "you are stupid",
		},
		{
			tag: "Internall error",
			fn:  Internal,
			mainType: ErrInternal,
			msg: "oh my god help",
		},
		{
			tag: "Not found",
			fn:  NotFound,
			mainType: ErrNotFound,
			msg: "where are little bear?",
		},
	}

	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			err := tc.fn(tc.msg)
			if !errors.Is(err, tc.mainType) {
				t.Fatalf("expedted [%s], got [%s]", ErrInvalidRequest, err)
			}

			if err.Error() != tc.msg {
				t.Fatalf("expedted [%s]m got [%s]", tc.msg, err.Error())
			}
		})
	}
}
