package main

import (
	"os"

	"github.com/Better-HPC/keystone-daemon/internal/cli"
	"github.com/Better-HPC/keystone-daemon/internal/meta"
)

func main() {
	// Build the application
	cmd := cli.CreateParser(meta.Version, meta.Name, meta.Description)

	// Parse CLi args
	cmd.SetArgs(os.Args[1:])

	// Execute the application and catch any errors
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}

	os.Exit(0)
}
