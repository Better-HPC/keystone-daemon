// Package keystone runs REST API plugins behind a managed server and API key authentication.
//
// Run is the single entry point. It performs every setup step itself, in a
// fixed order: parsing command-line arguments, preparing the data directory
// and database file, opening the database, migrating the schema, and finally
// dispatching to the selected command.
package keystoneDaemon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Better-HPC/keystone-daemon/cli"
	"github.com/Better-HPC/keystone-daemon/store"
)

// Process exit codes returned by Run.
const (
	exitSuccess = 0
	exitFailure = 1
)

// Config holds the application settings supplied by the plugin developer.
type Config struct {
	// DataDir is the directory used to hold application data.
	DataDir string

	// Version is the application version number.
	Version string

	// Name is the executable name shown in the CLI help and version output.
	Name string

	// Description is a short summary shown in the CLI help text.
	Description string
}

// Run executes the application CLI and returns a process exit code.
func Run(cfg Config) int {
	// Parse command-line arguments
	root, inv := cli.BuildParser(cfg.Name, cfg.Version, cfg.Description)

	// Parse commandline inputs
	if err := cli.ParseArgs(root, os.Args[1:]); err != nil {
		return exitFailure
	}

	// Help or version output was printed and there is no command to run
	if inv.Command == cli.CommandNone {
		return exitSuccess
	}

	// Prepare the data directory and database file
	ctx := context.Background()
	path := filepath.Join(cfg.DataDir, store.FileName)

	if err := store.InitAppDirectory(cfg.DataDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitFailure
	}

	if err := store.InitDatabaseFile(path); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitFailure
	}

	// Connect to the database and bring the schema up to date
	db, err := store.OpenConnection(ctx, path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitFailure
	}
	defer db.Close()

	if err := store.MigrateSchema(ctx, db); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitFailure
	}

	// Dispatch to the selected command
	switch inv.Command {
	case cli.CommandAuthCreate:
		err = runAuthCreate(ctx, db, inv.AuthCreate)
	case cli.CommandAuthDelete:
		err = runAuthDelete(ctx, db, inv.AuthDelete)
	case cli.CommandAuthList:
		err = runAuthList(ctx, db, inv.AuthList)
	case cli.CommandServe:
		err = runServe(ctx, db, inv.Serve)
	default:
		err = fmt.Errorf("no handler for command %q", inv.Command)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitFailure
	}

	return exitSuccess
}
