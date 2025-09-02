package main

import (
	"context"
	"fmt"

	"github.com/Yusu-f/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	// Get all feed follows for the current user
	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(feedFollows) == 0 {
		println("You are not following any feeds")
		return nil
	}

	println("Feeds you are following:")
	for _, follow := range feedFollows {
		fmt.Printf("* %s\n", follow.FeedUrl)
	}

	return nil
}
