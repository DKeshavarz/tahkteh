package shell

type context struct {
	args []string
	msg  string
}

func NewContext(args []string) Context {
	return &context{
		args: args,
	}
}

func (c *context) Args() []string {
	return c.args
}

func (c *context) Message() string {
	return c.msg
}

func (c *context) SetMessage(msg string) (err error) {
	c.msg = msg
	return
}
