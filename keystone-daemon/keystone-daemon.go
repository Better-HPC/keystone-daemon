// Package keystone is a library for building custom Keystone daemons.
//
// A daemon is defined by a [config.Config] value, which carries the
// daemon metadata (name, description, version, etc.), and the backend
// logic for each API operation. The library provides the rest of the
// application logic, including command line parsing, API key management,
// and HTTP request serving.
package keystone

import (
	"os"

	"github.com/Better-HPC/keystone-daemon/auth"
	"github.com/Better-HPC/keystone-daemon/cli"
	"github.com/Better-HPC/keystone-daemon/config"
)

// Process exit codes returned by Run.
const (
	exitSuccess = 0
	exitFailure = 1
)

// Run parses CLI arguments and executes the application according to the provided Config.
func Run(config config.Config) (int, error) {
	// Parse CLI arguments
	parser := cli.NewParser(config.Name, config.Description, config.Version)
	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)

	// Initialize API key storage
	authStore, err := auth.NewKeyStore(config.AuthPath)
	if err != nil {
		return exitFailure, err
	}
	defer authStore.Close()

	// Execute the application
	if err := ctx.Run(authStore, config); err != nil {
		return exitFailure, err
	}

	return exitSuccess, nil
}
