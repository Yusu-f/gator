package main

import (
	"github.com/Yusu-f/gator/internal/config"
	"github.com/Yusu-f/gator/internal/database"
)

type state struct {
	db  *database.Queries
	config *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.cmds[cmd.name](s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}