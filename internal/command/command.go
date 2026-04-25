package command

import (
	"bootDev_Gator/internal/state"
	"errors"
)

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Registry map[string]func(s *state.State, command Command) error
}

func (c *Commands) Run(s *state.State, command Command) error {
	existingCommand, ok := c.Registry[command.Name]
	if !ok {
		return errors.New("command not exists, use register to add new command")
	}
	err := existingCommand(s, command)
	if err != nil {
		return errors.New("executing the command failed\n")
	}
	return nil
}

func (c *Commands) Register(name string, f func(state *state.State, command Command) error) {
	c.Registry[name] = f
}
