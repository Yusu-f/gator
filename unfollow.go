package main

import (
	"context"
	"errors"
	"github.com/Yusu-f/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("insufficient arguments")
	}

	feedUrl := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), feedUrl)
	if err != nil {
		return err
	}

	err = s.db.UnFollowFeed(context.Background(), database.UnFollowFeedParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		return err
	}

	println("Feed unfollowed:")
	println("  Feed: " + feedUrl)
	println("  User: " + user.Name)

	return nil
}