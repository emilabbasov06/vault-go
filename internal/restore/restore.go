package restore

import (
	"os"
	"path/filepath"
	"vault-go/internal/config"
	"vault-go/internal/manifest"
)

func RestoreBackup(snapshot string, destination string) error {
	manifest, err := manifest.LoadManifest(snapshot)
	if err != nil {
		return err
	}

	home, err := config.GetHomeDir()
	if err != nil {
		return err
	}

	RestoreRoot(home, destination)
	if err = RestoreProject(manifest.Files); err != nil {
		return err
	}

	return nil
}

func RestoreRoot(home, root string) error {
	if err := os.MkdirAll(filepath.Join(home, root), 0755); err != nil {
		return err
	}

	return nil
}

func RestoreProject(files []manifest.FileManifest) error {
	return nil
}
