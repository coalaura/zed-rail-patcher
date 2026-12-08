package main

import (
	"archive/zip"
	"errors"
	"fmt"

	"railpatch/internal/install"
	"railpatch/internal/payload"
)

type installer struct {
	manifest    payload.Manifest
	entry       *zip.File
	demo        bool
	restoreOnly bool
}

func (i *installer) inspect(target string) install.Inspection {
	if !i.demo {
		return install.Inspect(i.manifest, target)
	}

	state := install.Stock

	if i.restoreOnly {
		state = install.Installed
	}

	return install.Inspection{State: state, Target: "Sample Zed installation", Backup: "Sample original backup"}
}

func (i *installer) execute(review install.Inspection, action install.Action, report install.Report) error {
	if action != install.Apply && action != install.Restore {
		return errors.New("no installation action selected")
	}

	if i.demo {
		report(100, "Preview finished. No files were changed.")

		return nil
	}

	return install.RunReviewed(i.manifest, i.entry, review, action, report)
}

func (i *installer) headless(target string, report install.Report) error {
	action := install.Apply

	if i.restoreOnly {
		action = install.Restore
	}

	if !i.demo {
		report(2, fmt.Sprintf("Zed %s · %s/%s", i.manifest.Version, i.manifest.OS, i.manifest.Arch))

		path, err := install.Locate(target)
		if err != nil {
			return err
		}

		target = path
	}

	if i.demo {
		return i.execute(i.inspect(target), action, report)
	}

	return install.Run(i.manifest, i.entry, target, i.restoreOnly, report)
}

func openInstaller(bundle string, demo, restore bool) (*installer, error) {
	i := &installer{demo: demo, restoreOnly: restore}

	if demo {
		return i, nil
	}

	if bundle == "" {
		return nil, errors.New("development build has no payload; use --demo or build a release")
	}

	m, entry, err := payload.Open(bundle)
	if err != nil {
		return nil, err
	}

	i.manifest = m
	i.entry = entry

	return i, nil
}
