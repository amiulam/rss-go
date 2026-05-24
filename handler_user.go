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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	username := cmd.Args[0]

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found: %w", err)
		}

		return fmt.Errorf("couldn't get user: %w", err)
	}

	if err := s.config.SetUser(user.Name); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("username: %s has been set\n", user.Name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	name := cmd.Args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err == nil {
		return fmt.Errorf("name already exists")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("couldn't get a user: %w", err)
	}

	payload := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Name:      name,
	}

	user, err := s.db.CreateUser(context.Background(), payload)
	if err != nil {
		return fmt.Errorf("couldn't create a user: %w", err)
	}

	err = s.config.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("user created successfully: %s\n", user.Name)
	fmt.Println(user)

	return nil
}

func handlerReset(s *state, cmd command) error {
	_, err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't delete users: %w", err)
	}

	if err := s.config.SetUser(""); err != nil {
		return fmt.Errorf("couldn't clear current user: %w", err)
	}

	fmt.Println("users table reset successfully")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get users: %w", err)
	}

	if len(users) == 0 {
		fmt.Println("users is empty")
		return nil
	}

	currentUser := s.config.CurrentUserName

	for _, user := range users {
		str := user.Name
		if user.Name == currentUser {
			str += " (current)"
		}
		fmt.Printf("* %s\n", str)
	}

	return nil
}
