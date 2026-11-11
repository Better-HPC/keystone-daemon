package internal

import "errors"

// ErrSchemaTooNew is returned by MigrateSchema when the database was migrated
// by a newer version of the application than the one currently running.
var ErrSchemaTooNew = errors.New("database schema is newer than this application supports")
