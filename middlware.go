package main

import (
	"context"
	"fmt"

	"github.com/amiulam/rss-go/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s.config.CurrentUserName == "" {
			return fmt.Errorf("no current user set")
		}

		user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return fmt.Errorf("couldn't get current user: %w", err)
		}

		return handler(s, cmd, user)
	}
}
