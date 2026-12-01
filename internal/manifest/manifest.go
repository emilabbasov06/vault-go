package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

type FolderManifest struct {
	Path string `json:"path"`
}

func NewFolderManifest(path string) (*FolderManifest, error) {
	if path == "" {
		return nil, fmt.Errorf("couldn't create folder manifest")
	}

	return &FolderManifest{Path: path}, nil
}

type Manifest struct {
	SnapshotID string           `json:"snapshot_id"`
	CreatedAt  time.Time        `json:"created_at"`
	Files      []FileManifest   `json:"files"`
	Folders    []FolderManifest `json:"folders"`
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

func (m *Manifest) AddFolder(folderM FolderManifest) {
	m.Folders = append(m.Folders, folderM)
}

func (m *Manifest) Save() error {
	if len(m.Files) == 0 {
		return fmt.Errorf("manifest inner list is empty")
	}

	main, err := config.GetMainDir()
	if err != nil {
		return err
	}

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

func (m *Manifest) Validate() error {
	seenPaths := make(map[string]FileManifest)

	if m == nil {
		return fmt.Errorf("manifest is nil")
	}

	if m.SnapshotID == "" {
		return fmt.Errorf("snapshot id is not provided")
	}

	if m.CreatedAt.IsZero() {
		return fmt.Errorf("manifest created time is zero")
	}

	for _, file := range m.Files {
		if file.Path == "" {
			return fmt.Errorf("file path is empty")
		}

		if file.Size < 0 {
			return fmt.Errorf("file size is negative")
		}

		if _, ok := seenPaths[file.Path]; !ok {
			seenPaths[file.Path] = file
		}
	}

	return nil
}

func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	loadedManifest := Manifest{}
	if err = json.Unmarshal(data, &loadedManifest); err != nil {
		return nil, err
	}

	if err = loadedManifest.Validate(); err != nil {
		return nil, err
	}

	return &loadedManifest, nil
}

func CheckSnapshot(snapshotID string) (string, bool) {
	main, err := config.GetMainDir()
	if err != nil {
		return "", false
	}

	snapshotPath := filepath.Join(main, "snapshots", snapshotID)
	_, err = os.ReadDir(snapshotPath)
	if err != nil {
		return "", false
	}

	return snapshotPath, true
}
