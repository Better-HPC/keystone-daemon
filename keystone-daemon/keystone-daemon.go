package keystonedaemon

import (
	"os"

	"github.com/Better-HPC/keystone-daemon/cli"
	"github.com/Better-HPC/keystone-daemon/db"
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
}

// Run parses command-line arguments and runs the selected command, returning an exit code.
func Run(config Config) int {
	parser := cli.CreateParser(config.Name, config.Description, config.Version)
	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		return exitFailure
	}

	err = db.CheckPermissions(config.DatabasePath)
	if err != nil {
		return exitFailure
	}

	conn, err := db.Open(config.DatabasePath)
	if err != nil {
		return exitFailure
	}

	err = db.Migrate(conn)
	if err != nil {
		return exitFailure
	}

	err = ctx.Run(conn)
	if err != nil {
		return exitFailure
	}

	return exitSuccess
}
