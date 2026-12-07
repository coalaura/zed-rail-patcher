//go:build windows || linux

package install

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"railpatch/internal/payload"
)

func TestTransaction(t *testing.T) {
	base := []byte("stock editor")
	next := []byte("modified editor")

	manifest := payload.Manifest{
		Format:   1,
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Version:  "1.31.0",
		Original: hash(base),
		Patched:  hash(next),
	}

	var archive bytes.Buffer

	writer := zip.NewWriter(&archive)

	entry, err := writer.Create("payload")
	if err != nil {
		t.Fatal(err)
	}

	err = payload.Encode(bytes.NewReader(base), bytes.NewReader(next), entry)
	if err != nil {
		t.Fatal(err)
	}

	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	reader, err := zip.NewReader(bytes.NewReader(archive.Bytes()), int64(archive.Len()))
	if err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "editor")

	try := func(manifest payload.Manifest, restore bool) error {
		return Run(manifest, reader.File[0], target, restore, func(int, string) {})
	}

	write := func(data []byte) {
		t.Helper()

		err := os.WriteFile(target, data, 0755)
		if err != nil {
			t.Fatal(err)
		}
	}

	read := func(want []byte) {
		t.Helper()

		data, err := os.ReadFile(target)
		if err != nil || !bytes.Equal(data, want) {
			t.Fatalf("editor %q, %v", data, err)
		}
	}

	write([]byte("another build"))

	if try(manifest, false) == nil {
		t.Fatal("accepted unknown base")
	}

	read([]byte("another build"))
	write(base)

	bad := manifest
	bad.Patched = hash([]byte("bad"))

	if try(bad, false) == nil {
		t.Fatal("accepted a corrupt output")
	}

	read(base)
	restoreModes := []bool{false, false, true, true, false}

	for _, restore := range restoreModes {
		err := try(manifest, restore)
		if err != nil {
			t.Fatal(err)
		}

		if restore {
			read(base)
		} else {
			read(next)
		}
	}

	release, err := lock(target + ".rail-lock")
	if err != nil {
		t.Fatal(err)
	}

	defer release()

	if try(manifest, true) == nil {
		t.Fatal("did not respect the concurrent install lock")
	}

	read(next)
}

func hash(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
