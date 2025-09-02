package main

import (
	"database/sql"
	"os"

	"github.com/Yusu-f/gator/internal/config"
	"github.com/Yusu-f/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	c := config.Read()
	db, err := sql.Open("postgres", c.Db_url)
	if err != nil {
		println(err.Error())
	}
	dbQueries := database.New(db)

	s := state{
		db:     dbQueries,
		config: &c,
	}
	commands := commands{
		cmds: make(map[string]func(*state, command) error),
	}

	commands.cmds["login"] = handlerLogin
	commands.cmds["register"] = handlerRegister
	commands.cmds["reset"] = handlerReset
	commands.cmds["users"] = handlerUsers
	commands.cmds["feeds"] = handlerFeeds
	commands.cmds["follow"] = middlewareLoggedIn(handlerFollow)
	commands.cmds["following"] = middlewareLoggedIn(handlerFollowing)
	commands.cmds["agg"] = middlewareLoggedIn(agg)
	commands.cmds["addfeed"] = middlewareLoggedIn(handlerAddFeed)
	commands.cmds["unfollow"] = middlewareLoggedIn(handlerUnfollow)
	commands.cmds["browse"] = middlewareLoggedIn(handlerBrowse)

	args := os.Args
	if len(args) < 2 {
		println("Insufficient arguments")
		os.Exit(1)
	}
	command_name := args[1]
	arguments := args[2:]

	err = commands.run(&s, command{name: command_name, args: arguments})
	if err != nil {
		println(err.Error())
		os.Exit(1)
	}
}
