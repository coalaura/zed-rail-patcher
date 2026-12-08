package main

import (
	"errors"
	"fmt"

	"railpatch/internal/gui"
	"railpatch/internal/install"
	"railpatch/internal/payload"
)

type installer struct {
	target  string
	restore bool
	demo    bool
	bundle  string
}

func (installation installer) run(report func(int, string), choose func() string, confirm func(gui.Review) bool) error {
	action := "Install activity bar"

	if installation.restore {
		action = "Restore original editor"
	}

	if installation.demo {
		review := gui.Review{
			Action:  action,
			Version: "Demo preview",
			Target:  "Sample Zed installation (no files will change)",
		}

		if confirm != nil && !confirm(review) {
			return gui.ErrCancelled
		}

		report(50, "Preview of the offline patcher.")
		report(100, "Demo finished. No files were changed.")

		return nil
	}

	if installation.bundle == "" {
		return errors.New("development build has no payload; use --demo or build a release")
	}

	manifest, entry, err := payload.Open(installation.bundle)
	if err != nil {
		return err
	}

	report(2, fmt.Sprintf("Zed %s - %s/%s", manifest.Version, manifest.OS, manifest.Arch))

	path, err := install.Locate(installation.target)
	if err != nil && installation.target == "" && choose != nil {
		report(5, "Select the installed Zed editor in the file picker.")

		selected := choose()
		if selected == "" {
			return gui.ErrCancelled
		}

		path, err = install.Locate(selected)
	}

	if err != nil {
		return err
	}

	review := gui.Review{
		Action:  action,
		Version: "Patch for Zed " + manifest.Version,
		Target:  path,
	}

	if confirm != nil && !confirm(review) {
		return gui.ErrCancelled
	}

	return install.Run(manifest, entry, path, installation.restore, report)
}
