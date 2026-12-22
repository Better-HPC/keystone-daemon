// Package db manages the SQLite API key database.
package db

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	// Pure-Go driver; no CGO required
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// fileMode restricts new database files to the owner.
const fileMode fs.FileMode = 0o600

// CheckPermissions verifies the database file is owner-only. Missing files pass.
func CheckPermissions(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("could not inspect database file %s: %w", path, err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("the database path %s must be a regular file", path)
	}

	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return fmt.Errorf("the database file %s has insecure permissions %04o; restrict them with chmod 600", path, perm)
	}

	return nil
}

// Open connects to the database, creating the file if needed.
func Open(path string) (*gorm.DB, error) {
	if path == "" {
		return nil, errors.New("the database path must not be empty")
	}

	// Pre-create the file so SQLite does not apply default permissions
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return nil, fmt.Errorf("could not create database file %s: %w", path, err)
	}
	file.Close()

	// Silence GORM so it does not write to stdout
	conn, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("could not open database %s: %w", path, err)
	}

	return conn, nil
}
