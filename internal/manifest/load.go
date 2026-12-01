package manifest

import (
	"fmt"
	"path/filepath"
)

func LoadManifest(snapshotID string) (*Manifest, error) {
	snapshotPath, exists := CheckSnapshot(snapshotID)
	if !exists {
		return nil, fmt.Errorf("snapshot with that id doesn't exist")
	}

	manifest, err := Load(filepath.Join(snapshotPath, "manifest.json"))
	if err != nil {
		return nil, err
	}

	return manifest, nil
}
