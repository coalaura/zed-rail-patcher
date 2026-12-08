//go:build windows || linux

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"railpatch/internal/install"
	"railpatch/internal/payload"
)

const (
	originalEditor = "stock editor"
	patchedEditor  = "rail editor"
)

func TestInspectorAndTransaction(t *testing.T) {
	dir := t.TempDir()

	target := filepath.Join(dir, "editor")

	err := os.WriteFile(target, []byte(originalEditor), 0755)
	if err != nil {
		t.Fatal(err)
	}

	in, err := openInstaller(installerFixture(t, originalEditor, patchedEditor), false, false)
	if err != nil {
		t.Fatal(err)
	}

	report := func(int, string) {}

	check := func(want install.State) install.Inspection {
		t.Helper()

		i := in.inspect(target)
		if i.State != want {
			t.Fatalf("got state %d, want %d: %+v", i.State, want, i)
		}

		return i
	}

	i := check(install.Stock)
	if i.Action(true) != install.NoAction {
		t.Fatal("restore-only mode offered install")
	}

	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("inspection wrote files: %v, %v", files, err)
	}

	err = in.execute(i, i.Action(false), report)
	if err != nil {
		t.Fatal(err)
	}

	i = check(install.Installed)
	if i.Action(false) != install.Restore {
		t.Fatal("expected undo")
	}

	err = os.WriteFile(i.Backup, []byte("damaged backup"), 0755)
	if err != nil {
		t.Fatal(err)
	}

	check(install.InvalidBackup)

	err = in.execute(i, install.Restore, report)
	if err == nil {
		t.Fatal("restored a changed backup")
	}

	err = os.Remove(i.Backup)
	if err != nil {
		t.Fatal(err)
	}

	check(install.InvalidBackup)

	err = os.WriteFile(i.Backup, []byte(originalEditor), 0755)
	if err != nil {
		t.Fatal(err)
	}

	err = in.execute(i, install.Restore, report)
	if err != nil {
		t.Fatal(err)
	}

	check(install.Stock)
	// A stale verified backup cannot prove that a subsequently modified editor is Rail.
	err = os.WriteFile(target, []byte("unrelated build"), 0755)
	if err != nil {
		t.Fatal(err)
	}

	recovery := check(install.Recoverable)
	if recovery.Action(false) != install.Restore {
		t.Fatal("verified backup should enable restore")
	}

	err = in.execute(i, install.Apply, report)
	if err == nil {
		t.Fatal("overwrote a changed editor")
	}
}

func TestHeadlessKeepsExplicitDirection(t *testing.T) {
	target := filepath.Join(t.TempDir(), "editor")

	err := os.WriteFile(target, []byte(originalEditor), 0755)
	if err != nil {
		t.Fatal(err)
	}

	in, err := openInstaller(installerFixture(t, originalEditor, patchedEditor), false, false)
	if err != nil {
		t.Fatal(err)
	}

	directions := []bool{false, false, true, true}

	report := func(int, string) {}

	for _, restore := range directions {
		in.restoreOnly = restore

		err := in.headless(target, report)
		if err != nil {
			t.Fatal(err)
		}

		want := patchedEditor

		if restore {
			want = originalEditor
		}

		got, err := os.ReadFile(target)
		if err != nil || string(got) != want {
			t.Fatalf("got %q, want %q (%v)", got, want, err)
		}
	}
}

func TestRestoreUsesBackupRatherThanCurrentEditorHash(t *testing.T) {
	target := filepath.Join(t.TempDir(), "editor")

	in, err := openInstaller(installerFixture(t, originalEditor, patchedEditor), false, false)
	if err != nil {
		t.Fatal(err)
	}

	report := func(int, string) {}

	write := func(path, value string) {
		t.Helper()

		err := os.WriteFile(path, []byte(value), 0755)
		if err != nil {
			t.Fatal(err)
		}
	}

	write(target, originalEditor)

	err = in.execute(in.inspect(target), install.Apply, report)
	if err != nil {
		t.Fatal(err)
	}

	write(target, "patch built outside the catalog")

	review := in.inspect(target)
	if review.State != install.Recoverable {
		t.Fatalf("expected backup recovery: %+v", review)
	}

	write(target, "changed after review")

	err = in.execute(review, install.Restore, report)
	if err == nil {
		t.Fatal("overwrote a changed target")
	}

	review = in.inspect(target)

	err = in.execute(review, install.Restore, report)
	if err != nil {
		t.Fatal(err)
	}

	state := in.inspect(target).State
	if state != install.Stock {
		t.Fatal("restore did not enable fresh install")
	}

	err = os.Remove(target)
	if err != nil {
		t.Fatal(err)
	}

	review = in.inspect(target)
	if review.Action(false) != install.Restore || review.Found != "" {
		t.Fatalf("missing target: %+v", review)
	}

	err = in.execute(review, install.Restore, report)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a later upstream release. Its own stock hash differs; the
	// receipt still identifies and verifies the older stock backup offline.
	in.manifest.Version = "2.0.0"
	in.manifest.Original = strings.Repeat("a", 64)
	write(target, "other revision")

	review = in.inspect(target)

	point := review.RestorePoint()
	if point.Version != "1.31.0" || point.Path == "" {
		t.Fatalf("cross-version backup: %+v", review)
	}

	err = in.execute(review, install.Restore, report)
	if err != nil {
		t.Fatal(err)
	}

	if in.inspect(target).State != install.OtherStock {
		t.Fatal("offered redundant restore of older stock")
	}

	write(target, "other revision")
	write(review.Backup, "broken")

	if in.inspect(target).Action(false) != install.NoAction {
		t.Fatal("offered corrupt backup")
	}
}

func TestHeadlessChoosesOnlyAnUnambiguousBackup(t *testing.T) {
	target := filepath.Join(t.TempDir(), "editor")

	report := func(int, string) {}

	var in *installer

	versions := []string{"1.0.0", "1.1.0"}

	for _, version := range versions {
		var err error

		in, err = openInstaller(installerFixture(t, version, version+" patched"), false, false)
		if err != nil {
			t.Fatal(err)
		}

		in.manifest.Version = version

		err = os.WriteFile(target, []byte(version), 0755)
		if err != nil {
			t.Fatal(err)
		}

		err = in.headless(target, report)
		if err != nil {
			t.Fatal(err)
		}
	}

	in.restoreOnly = true
	in.manifest.Version = "2.0.0"
	in.manifest.Original = strings.Repeat("b", 64)

	err := in.headless(target, report)
	if err == nil {
		t.Fatal("silently selected a different upstream version")
	}

	review := in.inspect(target)
	if len(review.Choices) != 2 {
		t.Fatalf("choices: %+v", review)
	}

	review.Selected = 1
	chosen := review.RestorePoint()

	err = in.execute(review, install.Restore, report)
	if err != nil {
		t.Fatal(err)
	}

	digest, err := payload.FileDigest(target)
	if err != nil || digest != chosen.Digest {
		t.Fatal("restored wrong backup", err)
	}
}

func installerFixture(t *testing.T, original, patched string) string {
	t.Helper()

	var data bytes.Buffer

	archive := zip.NewWriter(&data)

	manifest, err := archive.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}

	before, _ := payload.Digest(strings.NewReader(original))
	after, _ := payload.Digest(strings.NewReader(patched))

	err = json.NewEncoder(manifest).Encode(payload.Manifest{
		Format:   1,
		Version:  "1.31.0",
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Original: before,
		Patched:  after,
	})

	if err != nil {
		t.Fatal(err)
	}

	entry, err := archive.Create("payload")
	if err != nil {
		t.Fatal(err)
	}

	err = payload.Encode(strings.NewReader(original), strings.NewReader(patched), entry)
	if err != nil {
		t.Fatal(err)
	}

	err = archive.Close()
	if err != nil {
		t.Fatal(err)
	}

	return data.String()
}
