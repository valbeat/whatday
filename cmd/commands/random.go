package commands

import (
	"fmt"
	"github.com/valbeat/whatday/whatday"
	"math/rand"
	"time"

	"github.com/urfave/cli"
)

// CmdRandom prints a random article for the selected day.
func CmdRandom(c *cli.Context) error {
	day, err := selectedDate(c, time.Now())
	if err != nil {
		return err
	}
	articles, err := whatday.WhatDay(day)
	if err != nil {
		return cli.NewExitError(err, 1)
	}
	if len(articles) == 0 {
		return cli.NewExitError("no articles for "+day.Format(time.DateOnly), 1)
	}

	rand.Seed(time.Now().UnixNano())
	i := rand.Intn(len(articles))
	article := articles[i]
	fmt.Printf("%s\n%s\n", article.Title, article.Text)
	return nil
}
