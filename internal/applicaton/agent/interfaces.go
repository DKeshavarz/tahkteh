package agent

type Agent interface {
}

type agent struct {
}

func New() Agent {
	return &agent{}
}
