package auth

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	// Pure-Go driver; no CGO required
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// fileMode restricts new database files to the owner.
const fileMode fs.FileMode = 0o600

// busyTimeout makes a connection wait for a competing writer instead of failing.
const busyTimeout = "?_pragma=busy_timeout(5000)"

// checkPermissions verifies the database file is owner-only.
//
// Nonexistent file paths are silently ignored.
func checkPermissions(path string) error {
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

// openDatabase checks file permissions, connects to the database, and migrates
// the schema. Missing database files are automatically created.
func openDatabase(path string) (*gorm.DB, error) {
	if path == "" {
		return nil, errors.New("the database path must not be empty")
	}

	// Ensure connection options are not injected by the caller
	if strings.Contains(path, "?") {
		return nil, fmt.Errorf("the database path %s must not contain '?'", path)
	}

	// The order of the next three steps matters. Check before creating, because
	// O_CREATE follows symlinks: a dangling link would otherwise create its
	// target before being rejected. Check again after creating, to verify the
	// file that is actually on disk before SQLite uses it.
	if err := checkPermissions(path); err != nil {
		return nil, err
	}

	// Create the database file if it does not exist.
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return nil, fmt.Errorf("could not create database file %s: %w", path, err)
	}

	if err = file.Close(); err != nil {
		return nil, fmt.Errorf("could not safely close initial database connection: %w", err)
	}

	// Ensure the SQLite database uses secure file permissions
	if err := checkPermissions(path); err != nil {
		return nil, err
	}

	// Silence GORM so it does not write to stdout
	conn, err := gorm.Open(sqlite.Open(path+busyTimeout), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		return nil, fmt.Errorf("could not open database %s: %w", path, err)
	}

	// Migrate to the latest database schema
	if err := migrate(conn); err != nil {
		_ = closeDatabase(conn)
		return nil, err
	}

	return conn, nil
}

// closeDatabase releases the database connection.
func closeDatabase(conn *gorm.DB) error {
	sqlDB, err := conn.DB()
	if err != nil {
		return fmt.Errorf("could not access database handle: %w", err)
	}

	return sqlDB.Close()
}
