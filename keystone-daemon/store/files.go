package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Permissions applied to application data on disk.
const (
	dirMode  fs.FileMode = 0o700
	fileMode fs.FileMode = 0o600
)

// InitAppDirectory creates a data directory with owner-only permissions.
//
// An existing directory is assumed to be user managed and is left unmodified.
func InitAppDirectory(dir string) error {
	info, err := os.Stat(dir)
	switch {
	case err == nil:
		if !info.IsDir() {
			return fmt.Errorf("data path %q is not a directory", dir)
		}

		return nil

	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(dir, dirMode); err != nil {
			return fmt.Errorf("creating data directory: %w", err)
		}

		return nil

	default:
		return fmt.Errorf("inspecting data directory: %w", err)
	}
}

// InitDatabaseFile creates the database file and restricts it to owner read/write.
//
// Permissions are reapplied to an existing file, since the file holds
// credential data and must not remain readable by other users. SQLite gives
// its WAL and shared-memory sidecar files the same permissions as this file.
func InitDatabaseFile(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return fmt.Errorf("creating database file: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("creating database file: %w", err)
	}

	// The mode passed to OpenFile only applies at creation and is masked by
	// the umask, so the permissions are set explicitly in every case
	if err := os.Chmod(path, fileMode); err != nil {
		return fmt.Errorf("restricting database file permissions: %w", err)
	}

	return nil
}
