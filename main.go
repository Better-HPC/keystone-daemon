package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Better-HPC/keystone-daemon/internal/cli"
	"github.com/Better-HPC/keystone-daemon/internal/store"
)

// Placeholder development values
var version = "0.0.0"
var name = "myapp"
var description = "A description for myapp."
var dir = "./devel"

const ErrorExitCode = 1
const SuccessExitCode = 0

func run(version string, name string, desc string) {
	// Connect to database
	ctx := context.Background()
	db, err := store.Open(ctx, dir)
	if err != nil {
		fmt.Println(err)
		os.Exit(ErrorExitCode)
	}
	print("%v", db)

	// Build the application
	cmd := cli.CreateParser(version, name, desc)
	cmd.SetArgs(os.Args[1:])

	// Execute the application and catch any errors
	if err := cmd.Execute(); err != nil {
		os.Exit(ErrorExitCode)
	}

	os.Exit(SuccessExitCode)
}

func main() {
	run(
		version,
		name,
		description,
	)
}
