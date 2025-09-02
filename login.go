package main

import (
	"context"
	"errors"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("insufficient arguments")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return errors.New("user does not exist")
	}

	err = s.config.SetUser(cmd.args[0])
	if err != nil {
		return  err
	}
	println("user " + cmd.args[0] + " has been set")

	return nil
}
