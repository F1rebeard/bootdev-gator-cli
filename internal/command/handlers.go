package command

import (
	"bootDev_Gator/internal/database"
	"bootDev_Gator/internal/rssweb"
	"bootDev_Gator/internal/state"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

func HandlerLogin(s *state.State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return errors.New("login awaits only one argument")
	}
	existingUser, err := s.Database.GetUser(context.Background(), cmd.Args[0])
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Printf("User %#v not found in database\n", cmd.Args[0])
		os.Exit(1)
		return nil
	}
	if err != nil {
		return errors.New("GetUser failed")
	}
	err = s.Config.SetUser(existingUser.Name)
	if err != nil {
		return errors.New("setting user name failed")
	}
	fmt.Printf("User %v logged in!\n", existingUser.Name)
	return nil

}

func HandlerRegister(s *state.State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return errors.New("register requires a user name")
	}
	userName := cmd.Args[0]
	existingUser, err := s.Database.GetUser(context.Background(), userName)
	if errors.Is(err, sql.ErrNoRows) {
		newUser := database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      cmd.Args[0],
		}
		createdUser, err := s.Database.CreateUser(context.Background(), newUser)
		if err != nil {
			return err
		}
		err = s.Config.SetUser(createdUser.Name)
		if err != nil {
			return errors.New("setting user name failed")
		}
		fmt.Printf("New user %#v have been registered!\n", createdUser.Name)
		log.Printf("New user %+v have been registered!\n", createdUser)
		return nil
	}
	if err != nil {
		return errors.New("GetUser failed")
	}
	fmt.Printf("User %#v already exists!\n", userName)
	log.Printf("User %+v already exists!\n", existingUser)
	os.Exit(1)
	return nil
}

func HandlerReset(s *state.State, cmd Command) error {
	if len(cmd.Args) > 0 {
		return errors.New("reset command does not accept arguments")
	}
	err := s.Database.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Users have been reset")
	return nil
}

func HandlerGetUsers(s *state.State, cmd Command) error {
	if len(cmd.Args) > 0 {
		return errors.New("users command does not accept arguments")
	}
	users, err := s.Database.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		suffix := ""
		if s.Config.CurrentUserName == user.Name {
			suffix = " (current)"
		}
		fmt.Printf("* %s%s\n", user.Name, suffix)
	}
	return nil
}

func HandlerAgg(s *state.State, cmd Command) error {
	if len(cmd.Args) != 2 {
		return errors.New("agg requires time between requests argument and limit for feeds batch")
	}
	limit, err := strconv.Atoi(cmd.Args[1])
	if err != nil {
		return err
	}
	timeBetweenReqs, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %s\n", cmd.Args[0])
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		err = rssweb.ScrapeFeeds(s, int32(limit))
		if err != nil {
			log.Printf("Failed to scrape feeds: %v", err)
		}
	}
	return nil
}

func HandlerAddFeed(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) != 2 {
		return errors.New("add feed requires a feed name and feed url")
	}
	feedName := cmd.Args[0]
	feedUrl := cmd.Args[1]
	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedUrl,
		UserID:    user.ID,
	}
	createdFeed, err := s.Database.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return err
	}
	newFeedFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    createdFeed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err = s.Database.CreateFeedFollow(context.Background(), newFeedFollow)
	if err != nil {
		return err
	}
	fmt.Printf("New feed have been added!\n %+v\n", createdFeed)
	return nil
}

func HandlerGetFeeds(s *state.State, cmd Command) error {
	if len(cmd.Args) > 0 {
		return errors.New("get feed command does not accept arguments")
	}
	feeds, err := s.Database.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("Name: %s URL: %s User: %s\n", feed.FeedName, feed.Url, feed.UserName)
	}
	return nil
}

func HandlerFollow(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return errors.New("follow requires a feed URL")
	}
	feedUrl := cmd.Args[0]
	existingFeed, err := s.Database.GetFeedByUrl(context.Background(), feedUrl)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Printf("Feed %#v not found in database\n", feedUrl)
		os.Exit(1)
		return nil
	}
	if err != nil {
		return err
	}
	newFeedFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    existingFeed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	createdFeedFollow, err := s.Database.CreateFeedFollow(context.Background(), newFeedFollow)
	if err != nil {
		return err
	}
	fmt.Printf(
		"New feed %s for user %s have been added!\n",
		createdFeedFollow.FeedName,
		createdFeedFollow.UserName,
	)
	return nil
}

func HandlerUnfollow(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return errors.New("unfollow requires a feed URL")
	}
	feedUrl := cmd.Args[0]
	deleteFeedFollow := database.DeleteFeedFollowForUserParams{
		Name: user.Name,
		Url:  feedUrl,
	}
	result, err := s.Database.DeleteFeedFollowForUser(context.Background(), deleteFeedFollow)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		fmt.Printf("Feed %#v not found in database\n", feedUrl)
		return nil
	}
	fmt.Printf("Feed: %s for user: %s have been removed\n", feedUrl, user.Name)
	return nil
}

func HandlerFollowing(s *state.State, cmd Command) error {
	if len(cmd.Args) > 0 {
		return errors.New("following command does not accept arguments")
	}
	currentUserName := s.Config.CurrentUserName
	following, err := s.Database.GetFeedFollowForUser(context.Background(), currentUserName)
	if err != nil {
		return err
	}
	fmt.Printf("Following feed names:\n")
	for _, feedName := range following {
		fmt.Printf("* %v\n", feedName)
	}
	return nil
}

func HandlerBrowse(s *state.State, cmd Command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.Args) == 1 {
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			fmt.Printf("Can't parse %s to integer", cmd.Args[0])
			limit = 2
		}
	}
	params := database.GetPostsForUserParams{
		Name:  user.Name,
		Limit: int32(limit),
	}
	postsForUser, err := s.Database.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}
	for _, post := range postsForUser {
		fmt.Printf(
			"Title: %v\nUrl: %s\nDescription: %v\nPublish date:%v\n",
			post.Title.String,
			post.Url,
			post.Description.String,
			post.PublishedAt.Time,
		)
	}
	return nil
}
