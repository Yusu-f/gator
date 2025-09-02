package main

import (
	"context"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return err
	}
	println("Database reset successful - all users have been deleted")
	return nil
}
