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
	in, err := openInstaller(bundle, command.Bool("demo"), command.Bool("restore"))

	if command.Bool("headless") {
		if err != nil {
			return err
		}

		return in.headless(command.String("target"), func(percent int, message string) {
			fmt.Printf("%3d%%  %s\n", percent, message)
		})
	}

	config := gui.Config{Target: command.String("target"), RestoreOnly: command.Bool("restore"), OpenError: err}

	if err == nil {
		config.Version = in.manifest.Version
		config.Demo = in.demo
		config.Inspect = in.inspect
		config.Execute = in.execute
	}

	gui.Run(config)

	return nil
}
