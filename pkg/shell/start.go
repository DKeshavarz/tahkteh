package shell

import "fmt"

func (s *shell) Start() error {
	//todo
	for range 2 {
		s.prompt()
		str := s.read()
		array := s.tokenize(str)
		for _,val := range array {
			fmt.Print(val, "-")
		}
		fmt.Println()
	}
	return nil
}
