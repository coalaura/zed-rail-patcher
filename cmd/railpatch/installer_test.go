//go:build windows || linux

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"railpatch/internal/gui"
	"railpatch/internal/payload"
)

const (
	originalEditor = "stock editor"
	patchedEditor  = "rail editor"
)

func TestInstallationRequiresConfirmation(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "editor")

	err := os.WriteFile(target, []byte(originalEditor), 0755)
	if err != nil {
		t.Fatal(err)
	}

	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}

	installation := installer{target: target, bundle: installerFixture(t, originalEditor, patchedEditor)}
	choices := []bool{false, true}

	report := func(int, string) {}

	for _, restore := range choices {
		installation.restore = restore
		action := "Install activity bar"
		before := originalEditor
		after := patchedEditor

		if restore {
			action = "Restore original editor"
			before = patchedEditor
			after = originalEditor
		}

		for _, accept := range choices {
			prompts := 0

			err := installation.run(report, nil, func(review gui.Review) bool {
				prompts++

				if review.Action != action || review.Target != target || review.Version != "Patch for Zed 1.31.0" {
					t.Fatalf("unexpected confirmation: %+v", review)
				}

				return accept
			})

			if prompts != 1 || (!accept && !errors.Is(err, gui.ErrCancelled)) || (accept && err != nil) {
				t.Fatalf("restore=%v accept=%v: %d prompts, error %v", restore, accept, prompts, err)
			}

			want := before

			if accept {
				want = after
			}

			got, err := os.ReadFile(target)
			if err != nil || string(got) != want {
				t.Fatalf("editor contains %q, want %q: %v", got, want, err)
			}

			if !restore && !accept {
				files, err := os.ReadDir(dir)
				if err != nil || len(files) != 1 {
					t.Fatalf("cancel created installation files: %v, %v", files, err)
				}
			}
		}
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
