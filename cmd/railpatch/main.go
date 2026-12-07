package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"railpatch/internal/gui"
	"railpatch/internal/install"
	"railpatch/internal/payload"

	"github.com/urfave/cli/v3"
)

func main() {
	command := &cli.Command{
		Name:  "railpatch",
		Usage: "Install or restore the Zed activity bar patch",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "target", Usage: "custom editor binary or macOS .app"},
			&cli.BoolFlag{Name: "restore", Usage: "restore the original for this release"},
			&cli.BoolFlag{Name: "headless", Usage: "print the same progress to a terminal"},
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
	target := command.String("target")
	restore := command.Bool("restore")
	plain := command.Bool("headless")
	demo := command.Bool("demo")

	job := func(report func(int, string), choose func() string) error {
		if demo {
			report(50, "Preview of the offline patcher.")
			report(100, "Demo finished. No files were changed.")

			return nil
		}

		if bundle == "" {
			return errors.New("development build has no payload; use --demo or build a release")
		}

		manifest, entry, err := payload.Open(bundle)
		if err != nil {
			return err
		}

		report(2, fmt.Sprintf("Zed %s - %s/%s", manifest.Version, manifest.OS, manifest.Arch))

		path, err := install.Locate(target)
		if err != nil && target == "" && choose != nil {
			report(5, "Select the installed Zed editor in the file picker.")

			selected := choose()
			if selected == "" {
				return errors.New("no installation selected")
			}

			path, err = install.Locate(selected)
		}

		if err != nil {
			return err
		}

		return install.Run(manifest, entry, path, restore, report)
	}

	if plain {
		return job(func(percent int, message string) {
			fmt.Printf("%3d%%  %s\n", percent, message)
		}, nil)
	}

	status := gui.Run("Zed activity bar", job)
	if status != 0 {
		return cli.Exit("", status)
	}

	return nil
}
