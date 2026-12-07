package install

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"railpatch/internal/payload"
)

func targetEditor(target string) string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(target, "Contents", "MacOS", "zed")
	}

	return target
}

func match(path, expected string) error {
	actual, err := payload.FileDigest(targetEditor(path))
	if err != nil {
		return err
	}

	if actual != expected {
		return fmt.Errorf("editor hash mismatch at %s (expected %.12s, found %.12s)", path, expected, actual)
	}

	return nil
}

func writeFile(path string, mode os.FileMode, write func(*os.File) error) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode.Perm())
	if err != nil {
		return err
	}

	err = write(file)
	if err == nil {
		err = file.Chmod(mode.Perm())
	}

	if err == nil {
		err = file.Sync()
	}

	return errors.Join(err, file.Close())
}

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}

	defer source.Close()

	info, err := source.Stat()
	if err != nil {
		return err
	}

	return writeStream(to, info.Mode(), source)
}

func writeStream(path string, mode os.FileMode, source io.Reader) error {
	return writeFile(path, mode, func(destination *os.File) error {
		_, err := io.Copy(destination, source)

		return err
	})
}

func command(name string, args ...string) error {
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w %s", filepath.Base(name), err, strings.TrimSpace(string(output)))
	}

	return nil
}

func copyTarget(source, destination string) error {
	if runtime.GOOS == "darwin" {
		return command("/usr/bin/ditto", source, destination)
	}

	return copyFile(source, destination)
}

func verifyApp(path string) error {
	if runtime.GOOS == "darwin" {
		return command("/usr/bin/codesign", "--verify", "--deep", "--strict", path)
	}

	return nil
}

func stage(target, directory string, entry *zip.File) (string, error) {
	reader, err := entry.Open()
	if err != nil {
		return "", err
	}

	defer reader.Close()

	if runtime.GOOS == "darwin" {
		archive := filepath.Join(directory, "bundle.zip")

		err = writeStream(archive, 0600, reader)
		if err != nil {
			return "", err
		}

		err = command("/usr/bin/ditto", "-x", "-k", archive, directory)
		if err != nil {
			return "", err
		}

		path := filepath.Join(directory, "Zed.app")

		return path, verifyApp(path)
	}

	source, err := os.Open(target)
	if err != nil {
		return "", err
	}

	defer source.Close()

	info, err := source.Stat()
	if err != nil {
		return "", err
	}

	path := filepath.Join(directory, "new-editor")

	return path, writeFile(path, info.Mode(), func(destination *os.File) error {
		return payload.Decode(source, reader, destination)
	})
}
