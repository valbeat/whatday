package commands

import (
	"fmt"
	"github.com/valbeat/whatday/whatday"
	"time"

	"github.com/urfave/cli"
)

func selectedDate(c *cli.Context, now time.Time) (time.Time, error) {
	value := c.String("date")
	if value == "" {
		return now, nil
	}
	day, err := time.ParseInLocation(time.DateOnly, value, now.Location())
	if err != nil {
		return time.Time{}, cli.NewExitError("invalid --date: expected YYYY-MM-DD", 2)
	}
	return day, nil
}

// CmdList prints all articles for the selected day.
func CmdList(c *cli.Context) error {
	day, err := selectedDate(c, time.Now())
	if err != nil {
		return err
	}
	articles, err := whatday.WhatDay(day)
	if err != nil {
		return cli.NewExitError(err, 1)
	}

	for _, article := range articles {
		fmt.Printf("%s\n%s\n", article.Title, article.Text)
	}
	return nil
}
