package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/arayakim/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("usage: browse [limit]")
	}

	limit := int32(2)

	if len(cmd.args) == 1 {
		parsedLimit, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}

		if parsedLimit <= 0 {
			return fmt.Errorf("limit must be greater than zero")
		}

		limit = int32(parsedLimit)
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  limit,
		},
	)
	if err != nil {
		return err
	}

	if len(posts) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	for _, post := range posts {
		fmt.Printf("* %s\n", post.Title)
		fmt.Printf("  URL: %s\n", post.Url)

		if post.PublishedAt.Valid {
			fmt.Printf(
				"  Published: %s\n",
				post.PublishedAt.Time.Format(time.RFC1123),
			)
		}

		if post.Description.Valid {
			fmt.Printf("  Description: %s\n", post.Description.String)
		}

		fmt.Println()
	}

	return nil
}
