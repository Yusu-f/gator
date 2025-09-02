package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Yusu-f/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("insufficient arguments")
	}

	// Look up the feed by URL
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return errors.New("feed not found with that URL")
	}

	// Create the feed follow record
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	})
	if err != nil {
		// Check if it's a unique constraint violation
		if strings.Contains(err.Error(), "unique_feed_user_pair") {
			println("You are already following this feed")
			return nil
		}
		return err
	}

	println("Feed follow created:")
	println("  Feed: " + feedFollow.FeedName)
	println("  User: " + feedFollow.UserName)

	return nil
}
