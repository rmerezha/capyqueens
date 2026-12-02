//go:build !js

package storage

import (
	"errors"
	"os"
	"path/filepath"
)

// storageFilePath resolves the platform-specific user configuration path for saving progress.
func storageFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "capyqueens", storageKey+".json"), nil
}

// loadRaw reads the serialized progress file from disk, returning nil if it does not exist yet.
func loadRaw() ([]byte, error) {
	path, err := storageFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

// saveRaw ensures the configuration directory exists and writes the progress JSON file to disk.
func saveRaw(data []byte) error {
	path, err := storageFilePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}