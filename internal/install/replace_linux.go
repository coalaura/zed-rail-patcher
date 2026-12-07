package install

import (
	"fmt"
	"os"
	"path/filepath"
)

func replace(from, to string) error {
	return os.Rename(from, to)
}

func checkClosed(path string) error {
	processes, err := filepath.Glob("/proc/[0-9]*/exe")
	if err != nil {
		return err
	}

	for _, process := range processes {
		executable, err := os.Readlink(process)
		if err == nil && executable == path {
			return fmt.Errorf("quit Zed before patching %s", path)
		}
	}

	return nil
}
