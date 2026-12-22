package cli

import "github.com/alecthomas/kong"

// AuthCmd groups the authentication subcommands.
type AuthCmd struct {
	Create AuthCreateCmd `cmd:"" help:"Create a new API key."`
	List   AuthListCmd   `cmd:"" help:"List existing API keys."`
	Delete AuthDeleteCmd `cmd:"" help:"Delete existing API keys."`
}

// ServerCmd groups the server subcommands.
type ServerCmd struct {
	Serve ServerRunCmd `cmd:"" help:"Run the API server."`
}

// Options defines the top-level CLI.
type Options struct {
	Version kong.VersionFlag `help:"Display the application version."`

	Auth  AuthCmd   `cmd:"" help:"Manage API authentication keys."`
	Serve ServerCmd `cmd:"" help:"Manage the API server."`
}

// CreateParser returns a Kong parser for the application CLI.
//
// The parser exposes the application's commands and options, with help
// and version output populated from the supplied application metadata.
func CreateParser(name string, description string, version string) *kong.Kong {
	var options Options
	return kong.Must(&options,
		kong.Name(name),
		kong.Description(description),
		kong.Vars{"version": version},
		kong.UsageOnError(),
	)
}
