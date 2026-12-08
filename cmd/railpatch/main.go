package main

import (
	"context"
	"fmt"
	"os"

	"railpatch/internal/gui"

	"github.com/urfave/cli/v3"
)

func main() {
	command := &cli.Command{
		Name:  "railpatch",
		Usage: "Install or restore the Zed activity bar patch",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "target", Usage: "custom editor binary or macOS .app"},
			&cli.BoolFlag{Name: "restore", Usage: "restore the original for this release"},
			&cli.BoolFlag{Name: "headless", Usage: "run without a confirmation dialog and print progress"},
			&cli.BoolFlag{Name: "demo", Usage: "preview the window without touching an installation"},
		},
		Action: run,
	}

	err := command.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(_ context.Context, command *cli.Command) error {
	installation := installer{
		target:  command.String("target"),
		restore: command.Bool("restore"),
		demo:    command.Bool("demo"),
		bundle:  bundle,
	}

	if command.Bool("headless") {
		return installation.run(func(percent int, message string) {
			fmt.Printf("%3d%%  %s\n", percent, message)
		}, nil, nil)
	}

	status := gui.Run("Zed activity bar", installation.run)
	if status != 0 {
		return cli.Exit("", status)
	}

	return nil
}
