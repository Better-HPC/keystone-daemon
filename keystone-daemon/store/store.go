// Package store persists application data in a local SQLite database.
//
// The database lives in a single file inside an application data directory.
// Preparing it is split into individual steps that callers run in order:
// InitAppDirectory, InitDatabaseFile, OpenConnection, and MigrateSchema. The
// caller owns the returned connection pool and is responsible for closing it.
//
// This package supports keystone's internals and is importable only as a
// convenience. Its API may change in any release without notice.
package store

// FileName is the name of the database file created inside the data directory.
const FileName = "_auth.db"
