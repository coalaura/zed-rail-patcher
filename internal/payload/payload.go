// Package payload is the offline, exact-build envelope shared by CI and the patcher.
package payload

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
)

type Manifest struct {
	Format   int
	Version  string
	OS       string
	Arch     string
	Original string
	Patched  string
}

func Digest(reader io.Reader) (string, error) {
	hash := sha256.New()
	_, err := io.Copy(hash, reader)

	return hex.EncodeToString(hash.Sum(nil)), err
}

func FileDigest(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}

	defer file.Close()

	return Digest(file)
}

func Open(data string) (Manifest, *zip.File, error) {
	var manifest Manifest

	archive, err := zip.NewReader(strings.NewReader(data), int64(len(data)))
	if err != nil {
		return manifest, nil, err
	}

	file, err := archive.Open("manifest.json")
	if err != nil {
		return manifest, nil, err
	}

	defer file.Close()

	err = json.NewDecoder(io.LimitReader(file, 4096)).Decode(&manifest)
	if err != nil {
		return manifest, nil, err
	}

	if manifest.Format != 1 || len(manifest.Original) != 64 || len(manifest.Patched) != 64 || manifest.Version == "" {
		return manifest, nil, errors.New("invalid embedded manifest")
	}

	for _, entry := range archive.File {
		if entry.Name == "payload" {
			return manifest, entry, nil
		}
	}

	return manifest, nil, errors.New("embedded payload missing")
}
