package Commands

import (
	InternalRss "GatorRss/internal"
	"GatorRss/internal/database"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

func addFeedHandler(s *InternalRss.State, cmd InternalRss.Command, user database.User) error {
	if len(cmd.Arguments) != 2 {
		return fmt.Errorf("Invalid argument provided. Add Feed accepts 2 arguments NAME & URL")
	}

	params := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
		Url:       cmd.Arguments[1],
		UserID:    user.ID,
	}

	feed, err := s.Db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	_, err = addFollow(s, feed.Url, user)
	if err != nil {
		return err
	}

	fmt.Println("added the url")
	fmt.Println(feed)

	return nil
}

func listFeedsHandler(s *InternalRss.State, cmd InternalRss.Command) error {
	if len(cmd.Arguments) != 0 {
		return fmt.Errorf("Invalid argument provided. List Feeds accepts NO arguments.")
	}

	feedRows, err := s.Db.GetFeeds(context.Background())

	if err != nil {
		return err
	}

	for _, row := range feedRows {
		userName, err := s.Db.GetUserByID(context.Background(), row.UserID)
		if err != nil {
			return err
		}

		fmt.Println("", row.Name, row.Url, userName.Name)
	}

	return nil
}

func handleBrowse(s *InternalRss.State, cmd InternalRss.Command, user database.User) error {
	fmt.Printf("browsing for %s\n\n", user.Name)

	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("Invalid argument provided. List Feeds accepts optional argument for fetch size.")
	}

	var limit int32
	if len(cmd.Arguments) == 0 {
		limit = 2
	} else {
		convarg, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return err
		}
		limit = int32(convarg)
	}

	params := database.GetPostsByUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.Db.GetPostsByUser(context.Background(), params)
	if err != nil {
		return err
	}

	for i, post := range posts {
		fmt.Printf("%d. %v\n", i, post.Title)
		fmt.Printf("\tFound at %v\n", post.Url)
		if post.PublishedAt.Valid {
			fmt.Printf("\tPosted on %d, %d, %d\n", post.PublishedAt.Time.Local().Month(), post.PublishedAt.Time.Local().Day(), post.PublishedAt.Time.Local().Year())
		}
		fmt.Print("\n")

		if post.Description.Valid {
			fmt.Printf("\t%s\n\n", post.Description.String)
		}

	}

	return nil
}
