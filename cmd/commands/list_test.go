package commands

import (
	"flag"
	"testing"
	"time"

	"github.com/urfave/cli"
)

func TestCmdList(t *testing.T) {
	t.Skip("Only development")

	app := cli.NewApp()
	set := flag.NewFlagSet("", 0)
	c := cli.NewContext(app, set, nil)

	command := cli.Command{
		Action: CmdList,
	}
	err := command.Run(c)
	if err != nil {
		t.Error(err)
	}
}

func TestSelectedDate(t *testing.T) {
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		date string
		want string
	}{
		{"", "2026-01-05"},
		{"2024-02-29", "2024-02-29"},
		{"2023-02-29", ""},
		{"02/28/2026", ""},
	} {
		set := flag.NewFlagSet("list", flag.ContinueOnError)
		set.String("date", tc.date, "")
		day, err := selectedDate(cli.NewContext(cli.NewApp(), set, nil), now)
		if tc.want == "" {
			if err == nil {
				t.Errorf("expected invalid date %q to be rejected", tc.date)
			}
		} else if err != nil || day.Format(time.DateOnly) != tc.want || day.Location() != now.Location() {
			t.Errorf("date %q: got %v, %v", tc.date, day, err)
		}
	}
}
