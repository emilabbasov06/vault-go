package backup

import (
	"os"
	"path/filepath"
	"strings"
	"vault-go/internal/chunker"
	"vault-go/internal/config"
	"vault-go/internal/hasher"
	"vault-go/internal/manifest"
	"vault-go/internal/objectstore"
	"vault-go/internal/scanner"
)

func BackupProcess(bFolder string) error {
	mf := manifest.NewManifest()

	repo, err := config.ReadConf()
	if err != nil {
		return err
	}

	repo.Source = bFolder
	if err = config.WriteConf(repo); err != nil {
		return err
	}

	homeDir, _ := config.GetHomeDir()
	path := filepath.Join(homeDir, bFolder)
	entries, err := scanner.Scan(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		file, err := os.Open(entry.Path)
		if err != nil {
			return err
		}

		var chunkHashes []string
		if err = chunker.ChunkProcess(file, 1024*1024, func(chunk *chunker.Chunk) error {
			hash := hasher.Hash(chunk.Data)
			if err = objectstore.Put(hash, chunk.Data); err != nil {
				return err
			}

			chunkHashes = append(chunkHashes, hash)

			return nil
		}); err != nil {
			return err
		}

		entryPath := strings.ReplaceAll(entry.Path, homeDir, "")
		fileManifest, err := manifest.NewFileManifest(entryPath, entry.Size, chunkHashes)
		if err != nil {
			return err
		}

		if entry.IsDir {
			folderManifest, err := manifest.NewFolderManifest(entry.Path)
			if err != nil {
				return err
			}

			mf.AddFolder(*folderManifest)
		}

		if err = mf.AddFile(*fileManifest); err != nil {
			return err
		}

		if err = file.Close(); err != nil {
			return err
		}
	}

	if err = mf.Save(); err != nil {
		return err
	}

	return nil
}
