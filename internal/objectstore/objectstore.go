package objectstore

import (
	"fmt"
	"os"
	"path/filepath"
	"vault-go/internal/config"
)

func Put(hash string, data []byte) error {
	if hash == "" || data == nil {
		return fmt.Errorf("invalid params, can't store the object")
	}

	mainDir, err := config.GetMainDir()
	if err != nil {
		return err
	}

	objectFolder := hash[:2]
	object := hash[2:]
	objects := filepath.Join(mainDir, "objects", objectFolder)

	if err = os.MkdirAll(objects, 0755); err != nil {
		return err
	}

	file := filepath.Join(objects, object)
	if err = os.WriteFile(file, data, 0755); err != nil {
		return err
	}

	return nil
}

func Get(hash string) ([]byte, error) {
	mainDir, err := config.GetMainDir()
	if err != nil {
		return nil, err
	}

	objectFolder := hash[:2]
	object := hash[2:]
	objects := filepath.Join(mainDir, "objects")

	data, err := os.ReadFile(filepath.Join(objects, objectFolder, object))
	if err != nil {
		return nil, err
	}

	return data, nil
}
