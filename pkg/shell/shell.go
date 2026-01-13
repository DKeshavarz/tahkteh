package shell

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type shell struct {
	commands map[string]HandlerFunc
}

func New() Shell {
	return &shell{
		commands: make(map[string]HandlerFunc),
	}
}

// ---------- helpers ---------------------

func (s *shell) read() (str string) {
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func (s *shell) prompt() {
	fmt.Print("> ")
}

func (s *shell) tokenize(input string) (resault []string) {
	var lastword string
	for i := range input {
		if input[i] != ' ' {
			lastword += string(input[i])
		} else if lastword != "" {
			resault = append(resault, lastword)
			lastword = ""
		}
	}

	if len(lastword) > 0 {
		resault = append(resault, lastword)
	}
	return
}

func (s *shell) exe(c Context) error {
	args := c.Args()
	if len(args) == 0 {
		return nil
	}
	handler, ok := s.commands[args[0]]
	if !ok {
		return ErrCammandNotFound
	}

	return handler(c)
}

func (s *shell) show(msg string, err error) {
	if err != nil {
		fmt.Println(red, err.Error(), reset)
		return
	}
	if msg == "" {
		return
	}
	fmt.Println(msg)
}
