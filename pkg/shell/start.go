package shell

func (s *shell) Start() error {
	//todo
	for range 2 {
		s.prompt()
		str := s.read()
		tokens := s.tokenize(str)
		ctx := NewContext(tokens)
		err := s.exe(ctx)
		s.show(ctx.Message(), err)
	}
	return nil
}

func (s *shell) On(command string, fn HandlerFunc) {
	//TODO, invalid command = ""
	s.commands[command] = fn
}
