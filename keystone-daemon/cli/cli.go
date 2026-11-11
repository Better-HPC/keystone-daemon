// Package cli parses command-line arguments into typed options for the keystone daemon.
//
// The package is limited to argument parsing. ParseArgs records the selected
// command and its options in an Invocation and performs no work of its own,
// leaving all setup and dispatch to the caller.
//
// This package supports keystone's internals and is importable only as a
// convenience. Its API may change in any release without notice.
package cli

import (
	"os"

	"github.com/spf13/cobra"
)

// Command identifies the subcommand selected on the command line.
type Command string

// Commands that can be recorded in an Invocation.
const (
	CommandNone       Command = ""
	CommandAuthCreate Command = "auth create"
	CommandAuthDelete Command = "auth delete"
	CommandAuthList   Command = "auth list"
	CommandServe      Command = "serve"
)

// Invocation holds the command selected during parsing and its parsed options.
//
// Only the options field matching Command is meaningful. Command is left as
// CommandNone when parsing ends without selecting a command, such as when
// help or version output is requested.
type Invocation struct {
	Command    Command
	AuthCreate AuthCreateOptions
	AuthDelete AuthDeleteOptions
	AuthList   AuthListOptions
	Serve      ServeOptions
}

// BuildParser builds the top-level CLI command and the Invocation it populates.
func BuildParser(name string, version string, description string) (*cobra.Command, *Invocation) {
	inv := &Invocation{}
	cmd := &cobra.Command{
		Version: version,
		Use:     name,
		Short:   description,

		// Parsing failures are reported without repeating the full usage text
		SilenceUsage: true,
	}

	// Attach the desired subcommands
	cmd.AddCommand(
		newAuthCommand(inv),
		newServeCommand(inv),
	)

	// Disable subcommands added automatically by cobra
	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.SetHelpCommand(&cobra.Command{Use: "no-help", Hidden: true})

	// Override Cobra's default "<name> version <version>" output format
	cmd.SetVersionTemplate("{{.Name}} {{.Version}}\n")

	// Set output destinations for app messages
	cmd.SetOut(os.Stdout)
	cmd.SetErr(os.Stderr)

	return cmd, inv
}

// ParseArgs parses args against root and records the result in its Invocation.
//
// Parsing errors are printed by cobra before being returned.
func ParseArgs(root *cobra.Command, args []string) error {
	root.SetArgs(args)
	return root.Execute()
}
