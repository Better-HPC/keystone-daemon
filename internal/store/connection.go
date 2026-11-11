package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	// Register the pure-Go SQLite driver with database/sql
	_ "modernc.org/sqlite"
)

const driverName = "sqlite"

// connectionPragmas are applied by the driver to every new connection in the
// pool. The busy timeout comes first so later pragmas wait on locks held by
// other processes instead of failing immediately.
var connectionPragmas = []string{
	"busy_timeout(5000)",
	"foreign_keys(1)",
	"journal_mode(WAL)",
}

// openConnection opens a connection pool to the existing database at path
// and verifies it is reachable.
//
// The pool is closed again if the database cannot be reached, so callers
// receive either a live pool or an error, never both.
func openConnection(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, buildDSN(path))
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	return db, nil
}

// buildDSN constructs the driver connection string for the database at path.
//
// Using an immediate transaction lock makes write transactions acquire the
// database write lock at BEGIN, avoiding SQLITE_BUSY failures when two
// deferred transactions both try to upgrade from reading to writing.
func buildDSN(path string) string {
	query := url.Values{}
	for _, pragma := range connectionPragmas {
		query.Add("_pragma", pragma)
	}

	query.Set("_txlock", "immediate")

	return path + "?" + query.Encode()
}
