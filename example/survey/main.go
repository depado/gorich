package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/depado/gorich"
	"github.com/depado/gorich/survey"
)

func main() {
	ctx := context.Background()

	items := []survey.Item{
		{Label: "[bold]Ubuntu Desktop[/]", Description: "26.04.1 · 6.0 GiB"},
		{Label: "[bold]Debian DVD[/]", Description: "13.0 · 4.1 GiB"},
		{Label: "[bold]Fedora Workstation[/]", Description: "44 · 2.2 GiB"},
		{Label: "Windows 11", Description: "unsupported here", Disabled: true},
	}

	picked, err := survey.MultiSelect(ctx, "Select images to download",
		items, survey.WithDefaults(0), survey.WithMaxVisible(4))
	if err != nil {
		handle(err)
	}

	for _, i := range picked {
		gorich.Printf("[green]✓[/] %s\n", items[i].Label)
	}

	index, err := survey.Select(ctx, "Which image should be first?", items)
	if err != nil {
		handle(err)
	}
	gorich.Printf("[green]✓[/] first: %s\n", items[index].Label)

	ok, err := survey.Confirm(ctx, "Download now?", survey.WithDefault(true))
	if err != nil {
		handle(err)
	}
	if ok {
		gorich.Println("[bold green]Downloading…[/]")
	} else {
		gorich.Println("[dim]Nothing downloaded.[/]")
	}
}

func handle(err error) {
	if errors.Is(err, survey.ErrAborted) {
		fmt.Fprintln(os.Stderr, "aborted")
		os.Exit(0)
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
