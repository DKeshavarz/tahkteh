package shell

import "errors"

type HandlerFunc func(c *Context) error

var (
	ErrCammandNotFound = errors.New("command not found")
)

type Shell interface {
	Start() error
	On(command string, fn HandlerFunc)
}

type Context interface {
	String() error
}
