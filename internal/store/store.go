// Package store persists application data in a local SQLite database.
//
// The database lives in a single file inside an application data directory.
// Open is the single entry point: it prepares that directory and file with
// restrictive permissions, opens the connection pool, and applies any pending
// schema migrations before returning a ready-to-use Store.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

const FileName = "_auth.db"

// Store is a handle to the application database, backed by a connection pool.
type Store struct {
	db *sql.DB
}

// Open prepares the database under dir and returns a fully migrated Store.
//
// The directory is created with owner-only permissions if it does not exist.
// The database file is created if needed and restricted to owner read/write,
// even if it already existed with looser permissions. If any step fails, all
// resources opened so far are released and no Store is returned.
func Open(ctx context.Context, dir string) (*Store, error) {
	err := initAppDirectory(dir)
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, FileName)
	db, err := openConnection(ctx, path)
	if err != nil {
		return nil, err
	}

	if err := migrateSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrating database: %w", err)
	}

	return &Store{db: db}, nil
}
