package shell

type Shell interface {
	Start() error
}

type shell struct{}

func New() Shell {
	return &shell{}
}
