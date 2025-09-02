package main

import (
	"context"
	"errors"
	"time"

	"github.com/Yusu-f/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("insufficient arguments")
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Url:       cmd.args[1],
		UserID:    user.ID,
		Name:      cmd.args[0],
	})
	if err != nil {
		return err
	}

	// Automatically create a feed follow record for the current user
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	println("Feed added and followed:")
	println("  Name: " + feed.Name)
	println("  URL: " + feed.Url)
	println("  Created by: " + feedFollow.UserName)

	return nil
}
