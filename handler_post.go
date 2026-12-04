package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/inifomeeo/rssflow/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("usage: %s <limit> (optional)", cmd.Name)
	}

	limit := 2

	if len(cmd.Arguments) == 1 {
		parsedLimit, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}

		if parsedLimit <= 0 {
			return fmt.Errorf("limit must be greater than 0")
		}

		limit = parsedLimit
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: int32(limit),
	})
	if err != nil {
		return  fmt.Errorf("error getting posts: %w", err)
	}

	if len(posts) == 0 {
        fmt.Println("No posts found. Try following some feeds!")
        return nil
    }

	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)

		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
		
		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.String())
		} else {
            fmt.Println("Published: Unknown")
        }

		fmt.Println("--------------------")
	}

	return nil
}
