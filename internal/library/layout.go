package library

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Yukiniro/pinbox/internal/version"
)

// Managed directory layout. Authoritative data lives in library.db, files/
// and manifest.json. backups/ holds pre-upgrade snapshots. cache/ is
// rebuildable and can be skipped when copying or backing up the folder.
const (
	filesDir     = "files"
	backupsDir   = "backups"
	cacheDir     = "cache"
	thumbsDir    = "thumbs"
	manifestFile = "manifest.json"
	keepBackups  = 3
)

// Manifest is the on-disk marker written next to library.db.
type Manifest struct {
	Format            string `json:"format"`
	SchemaVersion     int    `json:"schema_version"`
	StoreID           string `json:"store_id"`
	CreatedAppVersion string `json:"created_app_version"`
}

func ensureLayout(root string) error {
	for _, dir := range []string{
		filepath.Join(root, filesDir),
		filepath.Join(root, backupsDir),
		filepath.Join(root, cacheDir, thumbsDir),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func writeManifest(root string, m Manifest) error {
	if m.Format == "" {
		m.Format = formatValue
	}
	if m.CreatedAppVersion == "" {
		m.CreatedAppVersion = version.String()
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	path := filepath.Join(root, manifestFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readManifest(root string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(root, manifestFile))
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}
