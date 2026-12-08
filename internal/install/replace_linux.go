package install

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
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

// A target appearing after review must not be overwritten during recovery.
func replaceMissing(from, to string) error {
	return unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
}
