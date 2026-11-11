package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const (
	dirMode fs.FileMode = 0o700
)

// initAppDirectory creates a data directory with owner-only permissions
//
// An existing directory is assumed to be user managed and is left unmodified.
func initAppDirectory(dir string) error {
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
