package install

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"railpatch/internal/payload"
)

type Report func(percent int, message string)

func Run(manifest payload.Manifest, entry *zip.File, target string, restore bool, report Report) error {
	if manifest.OS != runtime.GOOS || manifest.Arch != runtime.GOARCH {
		return fmt.Errorf("this asset targets %s/%s", manifest.OS, manifest.Arch)
	}

	report(8, "Checking "+target)

	release, err := lock(target + ".rail-lock")
	if err != nil {
		return fmt.Errorf("cannot lock installation (another patcher or insufficient permissions): %w", err)
	}

	defer release()

	before := manifest.Original
	after := manifest.Patched

	if restore {
		before, after = after, before
	}

	current, err := payload.FileDigest(targetEditor(target))
	if err != nil {
		return err
	}

	if current == after {
		err = verifyApp(target)
		if err != nil {
			return err
		}

		report(100, "Already in the requested state.")

		return nil
	}

	if current != before {
		return fmt.Errorf("this patch requires the exact official %s %s/%s build; installed hash %.12s does not match", manifest.Version, manifest.OS, manifest.Arch, current)
	}

	err = checkClosed(targetEditor(target))
	if err != nil {
		return err
	}

	stagingDir, err := os.MkdirTemp(filepath.Dir(target), ".rail-stage-")
	if err != nil {
		return err
	}

	defer os.RemoveAll(stagingDir)

	backup := target + ".rail-original-" + manifest.Original[:12]

	var next string

	if restore {
		report(30, "Verifying original backup.")

		err = match(backup, manifest.Original)
		if err != nil {
			return err
		}

		next = filepath.Join(stagingDir, "restore-"+filepath.Base(target))
		err = copyTarget(backup, next)
	} else {
		report(25, "Reconstructing the patched editor from the embedded payload.")
		next, err = stage(target, stagingDir, entry)
	}

	if err != nil {
		return err
	}

	report(60, "Verifying staged editor.")

	err = match(next, after)
	if err != nil {
		return err
	}

	err = verifyApp(next)
	if err != nil {
		return err
	}

	if !restore {
		report(75, "Saving the original installation.")

		err = saveBackup(target, backup, stagingDir, manifest.Original)
		if err != nil {
			return err
		}
	}

	err = checkClosed(targetEditor(target))
	if err != nil {
		return err
	}

	err = match(target, before)
	if err != nil {
		return fmt.Errorf("the installation changed during staging: %w", err)
	}

	report(92, "Replacing the verified editor.")

	err = replace(next, target)
	if err != nil {
		return fmt.Errorf("could not replace Zed; quit it and check write access: %w", err)
	}

	if restore {
		report(100, "Original Zed restored.")
	} else {
		report(100, "Installed. You can open Zed now.")
	}

	return nil
}

func saveBackup(target, backup, stagingDir, expected string) error {
	_, err := os.Lstat(backup)
	if err == nil {
		return match(backup, expected)
	}

	if !os.IsNotExist(err) {
		return err
	}

	saved := filepath.Join(stagingDir, "original-"+filepath.Base(target))

	err = copyTarget(target, saved)
	if err != nil {
		return err
	}

	err = match(saved, expected)
	if err != nil {
		return err
	}

	return os.Rename(saved, backup)
}
