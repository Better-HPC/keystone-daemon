package keystone

import (
	"context"
	"database/sql"

	"github.com/Better-HPC/keystone-daemon/cli"
)

// runAuthCreate executes the auth create command.
func runAuthCreate(ctx context.Context, db *sql.DB, opts cli.AuthCreateOptions) error {
	return errNotImplemented
}

// runAuthDelete executes the auth delete command.
func runAuthDelete(ctx context.Context, db *sql.DB, opts cli.AuthDeleteOptions) error {
	return errNotImplemented
}

// runAuthList executes the auth list command.
func runAuthList(ctx context.Context, db *sql.DB, opts cli.AuthListOptions) error {
	return errNotImplemented
}

// runServe executes the serve command.
func runServe(ctx context.Context, db *sql.DB, opts cli.ServeOptions) error {
	return errNotImplemented
}
