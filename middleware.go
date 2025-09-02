package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Yusu-f/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		// Get the current user from config
		user, err := s.db.GetUser(context.Background(), s.config.Current_user_name)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("user '%s' not found in database", s.config.Current_user_name)
			}
			return err
		}

		// Call the original handler with the user
		return handler(s, cmd, user)
	}
}
