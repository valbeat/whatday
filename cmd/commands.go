package main

import (
	"fmt"

	"github.com/valbeat/whatday/cmd/commands"
	"os"

	"github.com/urfave/cli"
)

var GlobalFlags []cli.Flag

var dateFlag = cli.StringFlag{
	Name:  "date",
	Usage: "look up a specific date (YYYY-MM-DD) instead of today",
}

var Commands = []cli.Command{
	{
		Name:   "random",
		Usage:  "",
		Action: commands.CmdRandom,
		Flags:  []cli.Flag{dateFlag},
	},
	{
		Name:   "list",
		Usage:  "",
		Action: commands.CmdList,
		Flags:  []cli.Flag{dateFlag},
	},
}

func CommandNotFound(c *cli.Context, command string) {
	fmt.Fprintf(os.Stderr, "%s: '%s' is not a %s command. See '%s --help'.", c.App.Name, command, c.App.Name, c.App.Name)
	os.Exit(2)
}
