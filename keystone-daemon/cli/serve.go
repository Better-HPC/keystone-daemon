package cli

import (
	"github.com/spf13/cobra"
)

// Default values for the serve command flags.
const (
	defaultHostname = "localhost"
	defaultPort     = 9080
)

// ServeOptions holds the parsed arguments for the serve command.
type ServeOptions struct {
	Hostname string
	Port     int
}

// newServeCommand builds the command for launching the HTTP server.
func newServeCommand(inv *Invocation) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Launch the HTTP server",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			inv.Command = CommandServe
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&inv.Serve.Hostname, "hostname", defaultHostname, "hostname to bind the server to")
	flags.IntVar(&inv.Serve.Port, "port", defaultPort, "port to listen on")

	return cmd
}
