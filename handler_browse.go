package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/amiulam/rss-go/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 1 {
		return fmt.Errorf("usage: %s [limit]", cmd.Name)
	}
	if len(cmd.Args) == 1 {
		parsed, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit %q: %w", cmd.Args[0], err)
		}
		if parsed <= 0 {
			return fmt.Errorf("limit must be > 0")
		}
		limit = parsed
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("no posts found")
		return nil
	}

	for _, post := range posts {
		published := "(unknown published time)"
		if post.PublishedAt.Valid {
			published = post.PublishedAt.Time.Format("2006-01-02 15:04:05")
		}

		fmt.Printf("%s\n", post.Title)
		fmt.Printf("- feed: %s\n", post.FeedName)
		fmt.Printf("- published: %s\n", published)
		fmt.Printf("- url: %s\n", post.Url)
		if post.Description.Valid && post.Description.String != "" {
			fmt.Printf("- description: %s\n", post.Description.String)
		}
		fmt.Println("---")
	}

	return nil
}
