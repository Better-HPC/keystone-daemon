// Package cli defines the application's command-line interface.
package cli

import (
	"fmt"
	"time"

	"github.com/alecthomas/kong"
)

// Options defines the top-level CLI.
type Options struct {
	// General options
	Version kong.VersionFlag `help:"Display the application version."`

	// Subcommands
	Auth  AuthCmd  `cmd:"" help:"Manage API keys."`
	Serve ServeCmd `cmd:"" help:"Run the API server."`
}

// AuthCmd groups the API key subcommands.
type AuthCmd struct {
	Create AuthCreateCmd `cmd:"" help:"Create a new API key."`
	List   AuthListCmd   `cmd:"" help:"List existing API keys."`
	Delete AuthDeleteCmd `cmd:"" help:"Delete API keys."`
}

// AuthCreateCmd defines the `auth create` command interface.
type AuthCreateCmd struct {
	Description string    `help:"Human-friendly description of the API key."`
	Expires     time.Time `help:"Optional expiration time in RFC 3339 format (e.g. 2027-01-01T00:00:00Z)." placeholder:"DATETIME"`
}

// AuthListCmd defines the `auth list` command interface.
type AuthListCmd struct{}

// AuthDeleteCmd defines the `auth delete` command interface.
type AuthDeleteCmd struct {
	IDs []uint `arg:"" name:"id" help:"ID(s) of the API key(s) to delete."`
}

// ServeCmd defines the `serve` command interface.
type ServeCmd struct {
	// Network options
	Host string `help:"Hostname or network interface to bind to." default:"127.0.0.1" group:"network"`
	Port int    `help:"Port to listen on." default:"8742" group:"network"`

	// TLS options
	TLSCert string `name:"tls-cert" help:"TLS certificate file." type:"existingfile" and:"tls" placeholder:"FILE" group:"tls"`
	TLSKey  string `name:"tls-key" help:"TLS private key file." type:"existingfile" and:"tls" placeholder:"FILE" group:"tls"`

	// Request options
	Timeout time.Duration `help:"HTTP timeout for incoming API requests." default:"30s" group:"request"`
}

// Validate checks user-provided arguments for the serve command.
func (c *ServeCmd) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("the server port must be between 1 and 65535 (got %d)", c.Port)
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("the server timeout must be greater than zero (got %s)", c.Timeout)
	}

	return nil
}

// CreateParser returns a Kong parser configured with the application CLI interface.
func CreateParser(name, description, version string) *kong.Kong {
	var options Options
	return kong.Must(&options,
		kong.Name(name),
		kong.Description(description),
		kong.UsageOnError(),
		kong.Vars{"version": version})
}
