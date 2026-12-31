package cli

import "github.com/alecthomas/kong"

// AuthCmd groups the `auth` subcommands.
type AuthCmd struct {
	Create AuthCreateCmd `cmd:"" help:"Create a new API key."`
	List   AuthListCmd   `cmd:"" help:"List existing API keys."`
	Delete AuthDeleteCmd `cmd:"" help:"Delete existing API keys."`
}

// ServerCmd groups the `server` subcommands.
type ServerCmd struct {
	Run ServerRunCmd `cmd:"" help:"Run the API server."`
}

// Interface defines the top-level CLI signature.
type Interface struct {
	Version kong.VersionFlag `help:"Display the application version."`

	Auth   AuthCmd   `cmd:"" help:"Manage API authentication keys."`
	Server ServerCmd `cmd:"" help:"Manage the API server."`
}

// NewParser returns a CLI parser configured with the given application options.
//
// The returned parser includes the complete, official application CLI, with
// help and version output populated from the supplied arguments.
func NewParser(name string, description string, version string) *kong.Kong {
	var options Interface
	return kong.Must(&options,
		kong.Name(name),
		kong.Description(description),
		kong.Vars{"version": version},
		kong.UsageOnError(),
	)
}
