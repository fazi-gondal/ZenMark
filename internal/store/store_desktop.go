//go:build !js

// Package store persists app preferences and session data to disk on desktop
// and window.localStorage on browsers (js/wasm).
package store

import (
	"os"
	"path/filepath"
)

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "zenmark")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// Read reads a named state blob from the user config directory.
func Read(key string) ([]byte, error) {
	return os.ReadFile(filepath.Join(configDir(), key))
}

// Write persists a named state blob atomically to the user config directory.
func Write(key string, data []byte) error {
	path := filepath.Join(configDir(), key)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
