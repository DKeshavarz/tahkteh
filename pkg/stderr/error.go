package stderr

import (
	"errors"
)

type StdErr interface {
	Error() string
	Unwrap() []error
}
type stdErr struct {
	errType error
	errMsg  error
}

func (s *stdErr) Error() string {

	if s.errMsg == nil {
		return ""
	}
	return s.errMsg.Error()
}

func (s *stdErr) Unwrap() []error {
	return []error{s.errType, s.errMsg}
}

var (
	ErrInvalidRequest  = errors.New("invalid request")
	ErrInvalidArgument = errors.New("invalid arguments")
	ErrInternal        = errors.New("internal error")
	ErrNotFound        = errors.New("not found")
)

func InvalidReq(msg string) error {
	return &stdErr{
		errType: ErrInvalidRequest,
		errMsg:  errors.New(msg),
	}
}

func InvalidArg(msg string) error {
	return &stdErr{
		errType: ErrInvalidArgument,
		errMsg:  errors.New(msg),
	}
}

func Internal(msg string) error {
	return &stdErr{
		errType: ErrInternal,
		errMsg:  errors.New(msg),
	}
}

func NotFound(msg string) error {
	return &stdErr{
		errType: ErrNotFound,
		errMsg:  errors.New(msg),
	}
}

func New(main, detail error) error {
	return &stdErr{
		errType: main,
		errMsg: detail,
	}
}
