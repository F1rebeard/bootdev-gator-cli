package rssweb

import (
	"bootDev_Gator/internal/database"
	"bootDev_Gator/internal/state"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
)

func ScrapeFeeds(s *state.State, limit int32) error {
	fetchedFeeds, err := s.Database.GetNextFeedToFetch(context.Background(), limit)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("No next feed to fetch, waiting for next tick...")
		return nil
	}
	if err != nil {
		return err
	}
	for _, feed := range fetchedFeeds {
		err = s.Database.MarkFeedFetched(context.Background(), feed.ID)
		if err != nil {
			return err
		}
	}
	var wg sync.WaitGroup
	for _, feed := range fetchedFeeds {
		wg.Add(1)
		go func(f database.Feed) {
			defer wg.Done()
			err := processFeed(s, f)
			if err != nil {
				return
			}
		}(feed)
	}
	wg.Wait()
	return nil
}

func createPostFromRSS(feedID uuid.UUID, rssItem RSSItem) database.CreatePostParams {
	title := toNullString(rssItem.Title)
	description := toNullString(rssItem.Description)
	publishedAt := toNullTime(rssItem.PubDate)
	postItem := database.CreatePostParams{
		ID:          uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Title:       title,
		Description: description,
		Url:         rssItem.Link,
		FeedID:      feedID,
		PublishedAt: publishedAt,
	}
	return postItem
}

func processFeed(s *state.State, feed database.Feed) error {
	fetchedFeed, err := FetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Println(err)
		return err
	}
	rssItems := fetchedFeed.Channel.Item
	var postsAdded int
	for _, rssItem := range rssItems {
		postToAdd := createPostFromRSS(feed.ID, rssItem)
		err = s.Database.CreatePost(context.Background(), postToAdd)
		if err != nil {
			log.Printf("Failed to add post to database, error: %v", err)
		} else {
			postsAdded++
		}
	}
	fmt.Printf("Added %d posts to database from feed %s\n", postsAdded, feed.Url)
	return nil
}

func toNullString(s string) sql.NullString {
	if s != "" {
		return sql.NullString{String: s, Valid: true}
	}
	return sql.NullString{Valid: false}
}

func toNullTime(s string) sql.NullTime {
	formats := []string{time.RFC1123Z, time.RFC1123}
	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}
