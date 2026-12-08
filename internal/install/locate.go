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

		return resolveTarget(path)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	paths := candidatePaths(home)
	seen := make(map[string]bool, len(paths))
	found := make([]string, 0, len(paths))

	for _, path := range paths {
		real, err := resolveTarget(path)
		if err != nil || seen[real] {
			continue
		}

		info, err := os.Stat(targetEditor(real))
		if err != nil && !os.IsNotExist(err) {
			continue
		}

		if err == nil && !info.Mode().IsRegular() {
			continue
		}

		if os.IsNotExist(err) && !hasAdjacentBackup(real) {
			continue
		}

		seen[real] = true
		found = append(found, real)
	}

	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", errors.New("no Zed installation was found in the default locations")
	default:
		return "", fmt.Errorf("select one of the detected installations: %s", strings.Join(found, ", "))
	}
}

// A removed editor can still have an adjacent backup. Resolve its parent
// while refusing to follow a broken target symlink.
func resolveTarget(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if !os.IsNotExist(err) {
		return real, err
	}

	_, statErr := os.Lstat(path)
	if !os.IsNotExist(statErr) {
		return "", err
	}

	parent, parentErr := filepath.EvalSymlinks(filepath.Dir(path))
	if parentErr != nil {
		return "", err
	}

	target := filepath.Join(parent, filepath.Base(path))
	if hasAdjacentBackup(target) {
		return target, nil
	}

	return "", err
}

func hasAdjacentBackup(target string) bool {
	entries, _ := os.ReadDir(filepath.Dir(target))
	prefix := filepath.Base(target) + ".rail-original-"

	for _, entry := range entries {
		suffix, ok := strings.CutPrefix(entry.Name(), prefix)
		if ok && len(suffix) == 12 {
			return true
		}
	}

	return false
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
