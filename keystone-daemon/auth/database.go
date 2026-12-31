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

// fileMode defines the default file permissions when creating a new database.
const fileMode fs.FileMode = 0o600

// busyTimeout defines timeout connection options for SQLite.
const busyTimeout = "?_pragma=busy_timeout(5000)"

// checkPermissions verifies a file's POSIX permissions are owner-only.
//
// Existing paths are validated against the following conditions:
//   - The path is a regular file (symbolic links are rejected).
//   - The file grants no permissions to the group or other users.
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

// openDatabase connects to the database at the given path.
//
// If a database does not exist at the given path, it is created.
// Databases are automatically migrated to the latest schema.
func openDatabase(path string) (*gorm.DB, error) {
	if path == "" {
		return nil, errors.New("the database path must not be empty")
	}

	// Ensure connection options are not injected by the caller
	if strings.Contains(path, "?") {
		return nil, fmt.Errorf("the database path %s must not contain '?'", path)
	}

	// Create the database file if it does not exist.
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return nil, fmt.Errorf("could not create database file %s: %w", path, err)
	}

	if err = file.Close(); err != nil {
		return nil, fmt.Errorf("could not safely close initial database connection: %w", err)
	}

	// Verify the database file uses secure file permissions
	if err := checkPermissions(path); err != nil {
		return nil, err
	}

	// Silence the GORM package so it does not write to stdout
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
