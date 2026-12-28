package keystonedaemon

import (
	"os"

	"github.com/Better-HPC/keystone-daemon/auth"
	"github.com/Better-HPC/keystone-daemon/cli"
	"github.com/Better-HPC/keystone-daemon/server"
)

// Process exit codes returned by Run.
const (
	exitSuccess = 0
	exitFailure = 1
)

// Config holds caller-provided application values.
type Config struct {
	Name         string
	Description  string
	Version      string
	DatabasePath string
	Handlers     server.Handlers
}

// Run parses CLI arguments and executes the application according to the provided Config.
func Run(config Config) (int, error) {
	// Parse CLI arguments
	parser := cli.NewParser(config.Name, config.Description, config.Version)
	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)

	// Initialize API key storage
	authStore, err := auth.NewKeyStore(config.DatabasePath)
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
