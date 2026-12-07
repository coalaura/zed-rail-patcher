// Command pack runs only at build time. The user receives one executable.
package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"railpatch/internal/payload"

	"github.com/urfave/cli/v3"
)

func main() {
	command := &cli.Command{
		Name:  "pack",
		Usage: "Package an offline Zed patch payload",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "base", Usage: "official editor binary"},
			&cli.StringFlag{Name: "editor", Usage: "modified editor binary"},
			&cli.StringFlag{Name: "app", Usage: "signed Darwin .app archived with ditto"},
			&cli.StringFlag{Name: "out", Usage: "output envelope"},
			&cli.StringFlag{Name: "version", Usage: "upstream version"},
			&cli.StringFlag{Name: "os", Usage: "target GOOS"},
			&cli.StringFlag{Name: "arch", Usage: "target GOARCH"},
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
	base := command.String("base")
	next := command.String("editor")
	app := command.String("app")
	output := command.String("out")
	manifest := payload.Manifest{
		Format:  1,
		Version: command.String("version"),
		OS:      command.String("os"),
		Arch:    command.String("arch"),
	}

	if (app != "") != (manifest.OS == "darwin") {
		return errors.New("darwin requires -app and other targets use binary deltas")
	}

	var err error

	manifest.Original, err = payload.FileDigest(base)
	if err != nil {
		return err
	}

	manifest.Patched, err = payload.FileDigest(next)
	if err != nil {
		return err
	}

	if manifest.Patched == manifest.Original {
		return errors.New("stock and patched editor are identical")
	}

	file, err := os.Create(output)
	if err != nil {
		return err
	}

	defer file.Close()

	archive := zip.NewWriter(file)

	entry, err := archive.Create("manifest.json")
	if err != nil {
		return err
	}

	err = json.NewEncoder(entry).Encode(manifest)
	if err != nil {
		return err
	}

	method := uint16(zip.Deflate)

	if app != "" {
		method = zip.Store
	}

	entry, err = archive.CreateHeader(&zip.FileHeader{Name: "payload", Method: method})
	if err != nil {
		return err
	}

	if app != "" {
		err = writeApp(entry, app)
	} else {
		err = writeDelta(entry, base, next)
	}

	if err != nil {
		return err
	}

	err = archive.Close()
	if err != nil {
		return err
	}

	return file.Sync()
}

func writeApp(output io.Writer, path string) error {
	app, err := os.Open(path)
	if err != nil {
		return err
	}

	defer app.Close()

	_, err = io.Copy(output, app)

	return err
}

func writeDelta(output io.Writer, basePath, nextPath string) error {
	base, err := os.Open(basePath)
	if err != nil {
		return err
	}

	defer base.Close()

	next, err := os.Open(nextPath)
	if err != nil {
		return err
	}

	defer next.Close()

	return payload.Encode(base, next, output)
}
