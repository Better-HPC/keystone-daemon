package cli

import (
	"github.com/spf13/cobra"
)

// Default values for the serve command flags.
const (
	defaultHostname = "localhost"
	defaultPort     = 9080
)

// serveOptions holds the parsed arguments for the serve command.
type serveOptions struct {
	hostname string
	port     int
}

// newServeCommand builds the command for launching the HTTP server.
func newServeCommand() *cobra.Command {
	opts := &serveOptions{}
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Launch the HTTP server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.hostname, "hostname", defaultHostname, "hostname to bind the server to")
	flags.IntVar(&opts.port, "port", defaultPort, "port to listen on")

	return cmd
}
