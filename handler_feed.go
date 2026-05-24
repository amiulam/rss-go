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

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	if s.config.CurrentUserName == "" {
		return fmt.Errorf("no current user set")
	}

	currentUser := s.config.CurrentUserName

	user, err := s.db.GetUser(context.Background(), currentUser)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found: %w", err)
		}

		return fmt.Errorf("couldn't get user: %w", err)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	payload := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}

	_, err = s.db.CreateFeed(context.Background(), payload)
	if err != nil {
		return fmt.Errorf("couldn't create a feed: %w", err)
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get users: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("users is empty")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("feed: %s | url: %s | username: %s\n", feed.Name, feed.Url, feed.Username)
	}

	return nil
}
