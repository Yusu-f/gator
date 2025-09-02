package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Yusu-f/gator/internal/database"
	"github.com/google/uuid"
)

func agg(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("missing time_between_reqs argument")
	}
	time_between_reqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %v", err)
	}

	fmt.Printf("Collecting feeds every %s\n", time_between_reqs)
	ticker := time.NewTicker(time_between_reqs)
	defer ticker.Stop()

	for {
		if err := scrapeFeeds(context.Background(), s); err != nil {
			return err
		}
		<-ticker.C
	}
}

func scrapeFeeds(ctx context.Context, s *state) error {
	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	rss, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}

	if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		return err
	}

	for _, item := range rss.Channel.Item {
		if item.Link == "" {
			continue
		}

		publishedAt, hasPublished := parsePublishedAt(item.PubDate)

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       sql.NullString{String: item.Title, Valid: item.Title != ""},
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: func() sql.NullTime {
				if hasPublished {
					return sql.NullTime{Time: publishedAt, Valid: true}
				}
				return sql.NullTime{Valid: false}
			}(),
			FeedID: feed.ID,
		}

		if _, err := s.db.CreatePost(ctx, params); err != nil {
			// Ignore unique constraint errors on url
			if isUniqueViolation(err) {
				continue
			}
			log.Printf("create post failed for url=%s: %v", item.Link, err)
			continue
		}
	}

	return nil
}

func parsePublishedAt(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 02 Jan 2006 15:04:05 MST",
		"Mon Jan 2 15:04:05 2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func isUniqueViolation(err error) bool {
	// Detect Postgres unique_violation (23505)
	// We avoid importing pq directly here; match by substring as a fallback.
	// If pq is available, try type assertion.
	type causer interface{ Error() string }
	if err == nil {
		return false
	}
	msg := err.Error()
	if msg == "" {
		return false
	}
	if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate key value") || strings.Contains(msg, "23505") {
		return true
	}
	return false
}
