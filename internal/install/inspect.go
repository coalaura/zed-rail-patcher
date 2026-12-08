package install

import (
	"fmt"
	"os"
	"runtime"

	"railpatch/internal/payload"
)

const (
	Unchecked State = iota
	Stock
	Installed
	Unknown
	InvalidBackup
	InvalidEditor
	Recoverable
	OtherStock
)

const (
	NoAction Action = iota
	Apply
	Restore
)

type State uint8

type Action uint8

type Inspection struct {
	State                    State
	Target, Backup           string
	Found, Original, Patched string
	Reason                   string
	Choices                  []Backup
	Selected                 int
}

func (i Inspection) Action(restoreOnly bool) Action {
	switch {
	case i.State == Installed || i.State == Recoverable:
		return Restore
	case i.State == Stock && !restoreOnly:
		return Apply
	default:
		return NoAction
	}
}

func (i Inspection) RestorePoint() Backup {
	if i.Selected >= 0 && i.Selected < len(i.Choices) {
		return i.Choices[i.Selected]
	}

	return Backup{}
}

// Inspect is read-only. Run repeats the checks under the installation lock.
func Inspect(m payload.Manifest, target string) Inspection {
	i := Inspection{Target: target, Original: m.Original, Patched: m.Patched}

	if m.OS != runtime.GOOS || m.Arch != runtime.GOARCH {
		i.State = InvalidEditor
		i.Reason = fmt.Sprintf("This installer targets %s/%s. Choose the download for %s/%s.", m.OS, m.Arch, runtime.GOOS, runtime.GOARCH)

		return i
	}

	path, err := Locate(target)
	if err != nil {
		i.Reason = err.Error()

		return i
	}

	i.Target = path
	i.Backup = backupPath(path, m.Original)

	i.Found, err = readCurrent(path)
	if err != nil {
		i.Reason = err.Error()

		return i
	}
	// On a stock editor, only an existing conflicting backup can block install.
	if i.Found == m.Original && verifyApp(path) == nil {
		i.State = Stock

		_, err := os.Lstat(i.Backup)
		if os.IsNotExist(err) {
			return i
		}

		if err == nil {
			err = verifyBackup(i.Backup, m.Original)
		}

		if err != nil {
			i.State = InvalidBackup
			i.Reason = "The existing backup must be checked before installing. " + err.Error()
		}

		return i
	}

	points, backupErr := verifiedBackups(m, path)

	var currentStock string

	for _, p := range points {
		if p.Digest == i.Found && verifyApp(path) == nil {
			currentStock = p.Version

			continue
		}

		i.Choices = append(i.Choices, p)
	}

	points = i.Choices
	if len(points) > 0 {
		i.State = Recoverable
		i.Backup = points[0].Path

		if recognizedPatch(m, i.Found) && verifyApp(path) == nil {
			i.State = Installed
			i.Patched = i.Found
		}

		return i
	}

	switch {
	case currentStock != "":
		i.State = OtherStock
		i.Reason = fmt.Sprintf("This editor already matches the verified original for Zed %s. Installing this Rail release requires stock Zed %s.", currentStock, m.Version)
	case backupErr != nil:
		i.State = InvalidBackup
		i.Reason = "No original backup passed verification. " + backupErr.Error()
	case recognizedPatch(m, i.Found):
		i.State = InvalidBackup
		i.Reason = "Rail is installed, but its original backup is missing. Reinstall the official editor to recover it."
	default:
		i.State = Unknown
		i.Reason = "The editor hash is unrecognized and no verified backup was found. Check the upstream version and architecture."
	}

	return i
}

// Empty means the editor is absent, never that its digest was unreadable.
func readCurrent(target string) (string, error) {
	path := targetEditor(target)

	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "", nil
	}

	if err != nil {
		return "", err
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("select the installed editor executable or macOS app bundle")
	}

	return payload.FileDigest(path)
}

func verifyBackup(path, expected string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("backup is a symbolic link: %s", path)
	}

	info, err = os.Stat(targetEditor(path))
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("backup editor is not a regular file: %s", path)
	}

	err = match(path, expected)
	if err != nil {
		return err
	}

	return verifyApp(path)
}
