package main

import (
	"bootDev_Gator/internal/command"
	"bootDev_Gator/internal/config"
	"bootDev_Gator/internal/database"
	"bootDev_Gator/internal/state"
	"database/sql"
	"fmt"
	"log"
	"os"
)
import _ "github.com/lib/pq"

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", cfg.DatabaseUrl)
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	currentState := state.State{Config: &cfg, Database: dbQueries}
	cmds := command.Commands{
		Registry: make(map[string]func(s *state.State, command command.Command) error),
	}
	cmds.Register("login", command.HandlerLogin)
	cmds.Register("register", command.HandlerRegister)
	cmds.Register("reset", command.HandlerReset)
	cmds.Register("users", command.HandlerGetUsers)
	cmds.Register("agg", command.HandlerAgg)
	cmds.Register("addfeed", command.MiddlewareLoggedIn(command.HandlerAddFeed))
	cmds.Register("feeds", command.HandlerGetFeeds)
	cmds.Register("follow", command.MiddlewareLoggedIn(command.HandlerFollow))
	cmds.Register("following", command.HandlerFollowing)
	cmds.Register("unfollow", command.MiddlewareLoggedIn(command.HandlerUnfollow))
	cmds.Register("browse", command.MiddlewareLoggedIn(command.HandlerBrowse))

	if len(os.Args) < 2 {
		fmt.Println("no command provided")
		os.Exit(1)
	}
	commandToRun := command.Command{Name: os.Args[1], Args: os.Args[2:]}
	err = cmds.Run(&currentState, commandToRun)
	if err != nil {
		fmt.Printf("error: %v", err)
		os.Exit(1)
	}
}
