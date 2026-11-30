package InternalRss

import (
	"GatorRss/internal/database"
	"context"
	"database/sql"
	"fmt"
	"html"
	"time"

	"github.com/google/uuid"
)

func ScrapeFeeds(s *State) error {
	trackedFeeds, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	for _, trackedFeed := range trackedFeeds {

		err = s.Db.UpdateFeed(context.Background(), trackedFeed.ID)
		if err != nil {
			return err
		}

		feed, err := fetchFeed(context.Background(), trackedFeed.Url)
		if err != nil {
			return fmt.Errorf("Could not fetch feed: %w", err)
		}

		title := html.UnescapeString(feed.Channel.Title)
		fmt.Println("Scraping Feed: ", title)

		for _, item := range feed.Channel.Item {
			count, err := s.Db.ContainsURL(context.Background(), item.Link)
			if count != 0 {
				fmt.Println("\tdatabase already contains ", item.Link)
				continue
			}

			description := sql.NullString{}
			if item.Description != "" {
				description.String = html.UnescapeString(item.Description)
				description.Valid = true
			}

			publish := sql.NullTime{}
			if item.PubDate != "" {
				publish.Time, err = time.Parse(time.RFC1123Z, item.PubDate)
				if err == nil {
					publish.Valid = true
				}
			}

			params := database.CreatePostParams{
				ID:          uuid.New(),
				UpdatedAt:   time.Now(),
				Title:       html.UnescapeString(item.Title),
				Url:         item.Link,
				Description: description,
				PublishedAt: publish,
				FeedID:      trackedFeed.ID,
			}

			post, err := s.Db.CreatePost(context.Background(), params)
			if err != nil {
				fmt.Println("\terror logging: ", err)
				continue
			}

			fmt.Println("\tAdded", post.Title)
		}
	}
	return nil
}
