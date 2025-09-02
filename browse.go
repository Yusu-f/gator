package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Yusu-f/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)
	if len(cmd.args) >= 1 {
		if v, err := strconv.Atoi(cmd.args[0]); err == nil && v > 0 {
			limit = int32(v)
		}
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return err
	}

	for _, p := range posts {
		fmt.Printf("- %s\n  %s\n", p.Title.String, p.Url)
	}
	return nil
}
