package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/arayakim/gator/internal/database"
	"github.com/arayakim/gator/internal/rss"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: agg <time_between_reqs>")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	if timeBetweenRequests <= 0 {
		return fmt.Errorf("duration must be greater than zero")
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			log.Printf("Error scraping feeds: %v", err)
		}
	}
}

func scrapeFeeds(s *state) error {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(ctx, feed.ID)
	if err != nil {
		return err
	}

	fmt.Printf("Fetching feed: %s\n", feed.Name)

	rssFeed, err := rss.FetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}

	for _, item := range rssFeed.Channel.Item {
		now := time.Now()

		description := sql.NullString{
			String: item.Description,
			Valid:  item.Description != "",
		}

		publishedAt := rss.ParsePublishedAt(item.PubDate)

		err := s.db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			Url:         item.Link,
			Description: description,
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		})

		if err != nil {
			log.Printf("Error saving post %q: %v", item.Title, err)
		}
	}

	return nil
}
