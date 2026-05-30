package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/amiulam/rss-go/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	user, err := s.db.GetUser(context.Background(), user.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found: %w", err)
		}

		return fmt.Errorf("couldn't get user: %w", err)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	feedPayload := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedPayload)
	if err != nil {
		return fmt.Errorf("couldn't create a feed: %w", err)
	}

	feedFollowPayload := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowPayload)
	if err != nil {
		return fmt.Errorf("couldn't create a feed follow: %w", err)
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("feeds is empty")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("feed: %s | url: %s | username: %s\n", feed.Name, feed.Url, feed.Username)
	}

	return nil
}
