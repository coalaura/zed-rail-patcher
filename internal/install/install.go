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
	return run(manifest, entry, Inspection{Target: target}, restore, report)
}

// RunReviewed binds consent to the target digest and backup shown by the GUI.
func RunReviewed(manifest payload.Manifest, entry *zip.File, review Inspection, action Action, report Report) error {
	if action == NoAction || action != review.Action(false) || (action == Restore && review.RestorePoint().Digest == "") {
		return fmt.Errorf("action is unavailable for this editor")
	}

	return run(manifest, entry, review, action == Restore, report)
}

func run(manifest payload.Manifest, entry *zip.File, review Inspection, restore bool, report Report) error {
	target := review.Target

	if manifest.OS != runtime.GOOS || manifest.Arch != runtime.GOARCH {
		return fmt.Errorf("this asset targets %s/%s", manifest.OS, manifest.Arch)
	}

	report(8, "Checking "+target)

	release, err := lock(target + ".rail-lock")
	if err != nil {
		return fmt.Errorf("cannot lock installation (another patcher or insufficient permissions): %w", err)
	}

	defer release()

	current, err := readCurrent(target)
	if err != nil {
		return err
	}

	targetWasMissing := false

	if current == "" {
		_, err := os.Lstat(target)
		targetWasMissing = os.IsNotExist(err)

		if err != nil && !targetWasMissing {
			return err
		}

		if err == nil && runtime.GOOS != "darwin" {
			return fmt.Errorf("cannot restore over an unreadable target at %s", target)
		}
	}

	if review.State != Unchecked && current != review.Found {
		return fmt.Errorf("the editor changed after review; check the installation again")
	}

	before := manifest.Original
	after := manifest.Patched
	backup := backupPath(target, manifest.Original)

	if restore {
		point := review.RestorePoint()
		if point.Digest == "" && current == manifest.Original && verifyApp(target) == nil {
			report(100, "Already in the requested state.")

			return nil
		}

		if point.Digest == "" {
			points, problem := verifiedBackups(manifest, target)
			if len(points) == 0 {
				if problem != nil {
					return fmt.Errorf("no verified backup: %w", problem)
				}

				return fmt.Errorf("no verified original backup for %s", target)
			}

			if len(points) > 1 && points[0].Digest != manifest.Original {
				return fmt.Errorf("multiple verified backups found; select the Zed version to restore in the wizard")
			}

			point = points[0]
		}

		if len(point.Digest) != 64 || point.Path != backupPath(target, point.Digest) {
			return fmt.Errorf("invalid restore point")
		}

		identity, ok := backupIdentity(manifest, target, point.Digest[:12])
		if !ok || identity != point {
			return fmt.Errorf("backup identity changed after review; check the installation again")
		}

		backup = point.Path
		before = current
		after = point.Digest
	}

	if current == after && verifyApp(target) == nil {
		report(100, "Already in the requested state.")

		return nil
	}

	if !restore {
		if current != before {
			return fmt.Errorf("this patch requires the exact official %s %s/%s build; installed hash %.12s does not match", manifest.Version, manifest.OS, manifest.Arch, current)
		}

		err := verifyApp(target)
		if err != nil {
			return err
		}
	}

	if current != "" {
		err := checkClosed(targetEditor(target))
		if err != nil {
			return err
		}
	}

	stagingDir, err := os.MkdirTemp(filepath.Dir(target), ".rail-stage-")
	if err != nil {
		return err
	}

	defer os.RemoveAll(stagingDir)

	var next string

	if restore {
		report(30, "Verifying original backup.")

		err = verifyBackup(backup, after)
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

		err = saveRecord(manifest, backup, stagingDir)
		if err != nil {
			return fmt.Errorf("save backup identity: %w", err)
		}
	}

	if current != "" {
		err := checkClosed(targetEditor(target))
		if err != nil {
			return err
		}
	}

	now, err := readCurrent(target)
	if err != nil {
		return err
	}

	if now != before {
		return fmt.Errorf("the installation changed during staging; check it again")
	}

	report(92, "Replacing the verified editor.")

	if targetWasMissing {
		err = replaceMissing(next, target)
	} else {
		err = replace(next, target)
	}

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
		return verifyBackup(backup, expected)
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
