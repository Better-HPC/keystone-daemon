// Package auth is responsible for managing API keys.
//
// Keys are generated from a cryptographically secure random source and
// returned in plaintext only once, at creation. Only the SHA-256 hash,
// creation, and expiration times are stored for each key. A presented key is
// considered valid if its hash matches an unexpired value from the database.
//
// Records are persisted in a SQLite file, which is automatically created if
// missing and migrated to the latest schema when opened. Database files are
// required to have POSIX permissions limited to their owner. Existing files
// with insecure permissions are refused by the application with an error.
package auth
