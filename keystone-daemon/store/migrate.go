package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrateSchema applies any pending schema migrations to the database.
//
// Migration is refused with ErrSchemaTooNew if the database was migrated by a
// newer version of the application than the one currently running.
func MigrateSchema(ctx context.Context, db *sql.DB) error {
	migrations, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("loading embedded migrations: %w", err)
	}

	// The provider is intentionally never closed. Provider.Close closes the
	// underlying *sql.DB, which is owned by the caller of this function.
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		return fmt.Errorf("creating migration provider: %w", err)
	}

	current, err := provider.GetDBVersion(ctx)
	if err != nil {
		return fmt.Errorf("reading schema version: %w", err)
	}

	latest := latestSchemaVersion(provider)
	if current > latest {
		return fmt.Errorf(
			"%w: database is at version %d, newest supported version is %d",
			ErrSchemaTooNew, current, latest,
		)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("applying migrations: %w", err)
	}

	return nil
}

// latestSchemaVersion returns the highest known migration version.
func latestSchemaVersion(provider *goose.Provider) int64 {
	var latest int64
	for _, source := range provider.ListSources() {
		if source.Version > latest {
			latest = source.Version
		}
	}

	return latest
}
