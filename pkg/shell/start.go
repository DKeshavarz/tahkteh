package shell

import "fmt"

func (s *shell) Start() error {
	//todo
	for range 2 {
		s.prompt()
		str := s.read()
		fmt.Println(str)
	}
	return nil
}
