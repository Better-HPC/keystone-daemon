package keystone_daemon

import (
	"os"

	"github.com/Better-HPC/keystone-daemon/auth"
	"github.com/Better-HPC/keystone-daemon/cli"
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

func Run(config Config) (int, error) {
	parser := cli.NewParser(config.Name, config.Description, config.Version)
	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)

	keys, err := auth.NewKeyStore(config.DatabasePath)
	if err != nil {
		return exitFailure, err
	}
	defer keys.Close()

	return exitSuccess, ctx.Run(keys)
}
