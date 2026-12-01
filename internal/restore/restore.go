package restore

import (
	"fmt"
	"vault-go/internal/manifest"
)

func RestoreBackup(snapshot string) error {
	manifest, err := manifest.LoadManifest(snapshot)
	if err != nil {
		return err
	}

	fmt.Println("restore.go")
	fmt.Println(manifest.Files[0].Chunks)
	return nil
}
