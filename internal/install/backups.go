package install

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"railpatch/internal/payload"
)

// Backup identifies one restore point. Path is derived from the installation,
// never taken from the on-disk metadata.
type Backup struct {
	Path    string
	Version string
	Digest  string
}

type backupRecord struct {
	Format   int
	Version  string
	OS       string
	Arch     string
	Original string
}

func backupPath(target, original string) string {
	return target + ".rail-original-" + original[:12]
}

func saveRecord(m payload.Manifest, backup, staging string) error {
	b, err := json.Marshal(backupRecord{Format: 1, Version: m.Version, OS: m.OS, Arch: m.Arch, Original: m.Original})
	if err != nil {
		return err
	}

	tmp := filepath.Join(staging, "backup-info.json")

	err = os.WriteFile(tmp, append(b, '\n'), 0600)
	if err != nil {
		return err
	}

	return os.Rename(tmp, backup+".json")
}

func backupIdentity(m payload.Manifest, target, suffix string) (Backup, bool) {
	path := filepath.Join(filepath.Dir(target), filepath.Base(target)+".rail-original-"+suffix)

	if suffix == m.Original[:12] {
		return Backup{path, m.Version, m.Original}, true
	}
	// rail.2 predates the full-digest backup record.
	if old, ok := rail2[m.OS+"/"+m.Arch]; ok && suffix == old.original[:12] {
		return Backup{path, "1.31.0", old.original}, true
	}

	var record backupRecord

	meta, err := os.Lstat(path + ".json")
	if err != nil || !meta.Mode().IsRegular() || meta.Size() > 4096 {
		return Backup{}, false
	}

	b, err := os.ReadFile(path + ".json")
	if err != nil || json.Unmarshal(b, &record) != nil || record.Format != 1 || record.OS != m.OS || record.Arch != m.Arch || record.Version == "" {
		return Backup{}, false
	}

	digest, err := hex.DecodeString(record.Original)
	if err != nil || len(digest) != 32 || !strings.HasPrefix(record.Original, suffix) {
		return Backup{}, false
	}

	return Backup{path, record.Version, record.Original}, true
}

// Only adjacent backups of this target participate. A short filename hash
// alone is insufficient. Prefer the stock build from this installer.
func verifiedBackups(m payload.Manifest, target string) ([]Backup, error) {
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		return nil, err
	}

	var (
		backups []Backup
		issues  []error
	)

	prefix := filepath.Base(target) + ".rail-original-"

	for _, e := range entries {
		suffix, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok || len(suffix) != 12 {
			continue
		}

		b, ok := backupIdentity(m, target, suffix)
		if !ok {
			issues = append(issues, fmt.Errorf("no full verification hash for %s", e.Name()))

			continue
		}

		err := verifyBackup(b.Path, b.Digest)
		if err != nil {
			issues = append(issues, err)

			continue
		}

		backups = append(backups, b)

		if b.Digest == m.Original {
			copy(backups[1:], backups[:len(backups)-1])
			backups[0] = b
		}
	}

	return backups, errors.Join(issues...)
}
