package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func Locate(explicit string) (string, error) {
	if explicit != "" {
		path, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}

		return filepath.EvalSymlinks(path)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	paths := candidatePaths(home)
	seen := make(map[string]bool, len(paths))
	found := make([]string, 0, len(paths))

	for _, path := range paths {
		real, err := filepath.EvalSymlinks(path)
		if err != nil || seen[real] {
			continue
		}

		info, err := os.Stat(targetEditor(real))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}

		seen[real] = true
		found = append(found, real)
	}

	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", errors.New("could not find an official Zed install; run again with --target PATH")
	default:
		return "", fmt.Errorf("multiple installations found: %s. Select one with --target PATH", strings.Join(found, ", "))
	}
}

func candidatePaths(home string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"/Applications/Zed.app", filepath.Join(home, "Applications", "Zed.app")}
	case "windows":
		roots := []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles")}
		paths := make([]string, 0, len(roots)*2)

		for _, root := range roots {
			if root != "" {
				paths = append(paths, filepath.Join(root, "Programs", "Zed", "Zed.exe"), filepath.Join(root, "Zed", "Zed.exe"))
			}
		}

		return paths
	case "linux":
		paths := make([]string, 0, 4)
		paths = append(paths, filepath.Join(home, ".local", "zed.app", "libexec", "zed-editor"), "/opt/zed.app/libexec/zed-editor", "/usr/local/zed.app/libexec/zed-editor")

		cli, err := exec.LookPath("zed")
		if err != nil {
			return paths
		}

		cli, err = filepath.EvalSymlinks(cli)
		if err == nil {
			paths = append(paths, filepath.Join(filepath.Dir(cli), "..", "libexec", "zed-editor"))
		}

		return paths
	default:
		return nil
	}
}
