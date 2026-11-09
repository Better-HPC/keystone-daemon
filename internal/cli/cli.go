package cli

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

// errNotImplemented is returned by commands whose behavior has not been written yet.
var errNotImplemented = errors.New("command not implemented")

// CreateParser builds the top-level CLI command with all necessary subparsers.
func CreateParser(version string, name string, description string) *cobra.Command {
	cmd := &cobra.Command{
		Version: version,
		Use:     name,
		Short:   description,
	}

	// Attach the desired subparsers
	cmd.AddCommand(
		newAuthCommand(),
		newServeCommand(),
	)

	// Disable subparsers added automatically by cobra
	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.SetHelpCommand(&cobra.Command{Use: "no-help", Hidden: true})

	// Override Cobra's default "<name> version <version>" output format
	cmd.SetVersionTemplate("{{.Name}} {{.Version}}\n")

	// Set output destinations for app messages
	cmd.SetOut(os.Stdout)
	cmd.SetErr(os.Stderr)

	return cmd
}
