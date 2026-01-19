package shell

import "errors"

type HandlerFunc func(c Context) error

type Context interface {
	Args() []string
	Message() string
	SetMessage(string) error
}

type Shell interface {
	Start() error
	On(command string, fn HandlerFunc)
	Show(msg string)
}

var (
	ErrCammandNotFound = errors.New("command not found")
)

const (
	reset = "\033[0m"
	red   = "\033[31m"
	// green   = "\033[32m"
	// yellow  = "\033[33m"
	// blue    = "\033[34m"
	// magenta = "\033[35m"
	// cyan    = "\033[36m"
	// gray    = "\033[37m"
	// white   = "\033[97m"
)
