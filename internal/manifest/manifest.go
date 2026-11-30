package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"uuid"
	"vault-go/internal/config"
)

type FileManifest struct {
	Path   string   `json:"path"`
	Size   int64    `json:"size"`
	Chunks []string `json:"chunks"`
}

func NewFileManifest(path string, size int64, chunks []string) (*FileManifest, error) {
	if size < 0 || len(chunks) == 0 {
		return nil, fmt.Errorf("couldn't create file manifest")
	}

	return &FileManifest{
		Path:   path,
		Size:   size,
		Chunks: chunks,
	}, nil
}

type Manifest struct {
	SnapshotID string         `json:"snapshot_id"`
	CreatedAt  time.Time      `json:"created_at"`
	Files      []FileManifest `json:"files"`
}

func NewManifest() *Manifest {
	return &Manifest{
		SnapshotID: uuid.NewV7().String(),
		CreatedAt:  time.Now(),
	}
}

func (m *Manifest) AddFile(fileM FileManifest) error {
	if len(fileM.Chunks) == 0 {
		return fmt.Errorf("file manifest you wanted to add is empty")
	}

	m.Files = append(m.Files, fileM)

	return nil
}

func (m *Manifest) Save() error {
	if len(m.Files) == 0 {
		return fmt.Errorf("manifest inner list is empty")
	}

	main, err := config.GetMainDir()
	if err != nil {
		return err
	}

	home, err := config.GetHomeDir()
	if err != nil {
		return err
	}

	fmt.Println(main)
	fmt.Println(strings.ReplaceAll(main, home, ""))

	snapshotPath := filepath.Join(main, "snapshots", m.SnapshotID)
	if err = os.MkdirAll(snapshotPath, 0755); err != nil {
		return err
	}

	data, err := json.Marshal(m)
	if err != nil {
		return err
	}

	manifestPath := filepath.Join(snapshotPath, "manifest.json")
	if err = os.WriteFile(manifestPath, data, 0755); err != nil {
		return err
	}

	return nil
}

func Load(path string) (*Manifest, error) {
	if !strings.Contains(path, "manifest.json") {
		return nil, fmt.Errorf("'manifest.json' doesn't exist in the provided path")
	}

	return nil, nil
}
