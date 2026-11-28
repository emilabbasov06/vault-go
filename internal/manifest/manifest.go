package manifest

import "fmt"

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
	Files []FileManifest `json:"files"`
}

func NewManifest() *Manifest {
	return &Manifest{}
}

func (m *Manifest) AddFile(fileM FileManifest) error {
	if len(fileM.Chunks) == 0 {
		return fmt.Errorf("file manifest you wanted to add is empty")
	}

	m.Files = append(m.Files, fileM)

	return nil
}

// creates manifest.json file (it doesn't work yet)
func (m *Manifest) Save() error {
	if len(m.Files) == 0 {
		return fmt.Errorf("manifest inner list is empty")
	}

	return nil
}
