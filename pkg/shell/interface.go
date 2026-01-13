package shell

type HandlerFunc func (c *Context) error

type Shell interface {
	Start() error
	On(command string,fn HandlerFunc)
}

type Context interface {
	String() error
}