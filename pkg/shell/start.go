package shell

import "fmt"

func (s *shell) Start() error {
	for {
		s.prompt()
		str := s.read()
		tokens := s.tokenize(str)
		ctx := NewContext(tokens)
		err := s.exe(ctx)
		s.show(ctx.Message(), err)
	}
}

func (s *shell) On(command string, fn HandlerFunc) {
	if fn == nil || command == "" {
		return
	}
	s.commands[command] = fn
}

func (s *shell) Show(msg string) {
	fmt.Println(msg)
	s.prompt()
}