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

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}

	url := cmd.Args[0]

	user, err := s.db.GetUser(context.Background(), user.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found: %w", err)
		}

		return fmt.Errorf("couldn't get user: %w", err)
	}

	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("feed not found %w", err)
		}
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	payload := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), payload)
	if err != nil {
		return fmt.Errorf("couldn's create feed follow: %w", err)
	}

	fmt.Println("feed follows created")
	fmt.Printf("username: %s\n", feedFollow.UserName)
	fmt.Printf("feed name: %s\n", feedFollow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedFolows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("couldn't get feed follows: %w", err)
	}

	if len(feedFolows) == 0 {
		fmt.Println("feeds follows is empty")
		return nil
	}

	for _, feedFollow := range feedFolows {
		fmt.Printf("feedname: %s\n", feedFollow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}

	url := cmd.Args[0]

	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("feed not found %w", err)
		}
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	payload := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, err = s.db.DeleteFeedFollow(context.Background(), payload)
	if err != nil {
		return fmt.Errorf("couldn's unfollow feed: %w", err)
	}

	fmt.Println("you've unfollow this feed")
	fmt.Printf("- name :%s\n", feed.Name)
	fmt.Printf("- url :%s\n", feed.Url)

	return nil
}
