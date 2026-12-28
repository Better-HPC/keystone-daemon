package cli

import (
	"fmt"
	"net/http"
	"time"

	keystonedaemon "github.com/Better-HPC/keystone-daemon"
	"github.com/Better-HPC/keystone-daemon/server"
)

// ServerRunCmd defines the `server run` command.
type ServerRunCmd struct {
	// Network options
	Address string `help:"Network address to bind to." default:"127.0.0.1:8233" group:"network"`

	// TLS options
	TLSCert string `name:"tls-cert" help:"TLS certificate file." type:"existingfile" and:"tls" placeholder:"FILE" group:"tls"`
	TLSKey  string `name:"tls-key" help:"TLS private key file." type:"existingfile" and:"tls" placeholder:"FILE" group:"tls"`

	// Request options
	Timeout time.Duration `help:"HTTP timeout for incoming API requests." default:"30s" group:"request"`
}

// Validate ensures user-provided arguments are valid.
func (c *ServerRunCmd) Validate() error {
	if c.Timeout <= 0 {
		return fmt.Errorf("the server timeout must be greater than zero (got %s)", c.Timeout)
	}

	return nil
}

// Run launches the allocation management API server.
func (c *ServerRunCmd) Run(config keystonedaemon.Config) error {
	// Initialize the API server
	apiServer, err := server.NewServer(c.Address, c.Timeout, config.Handlers)
	if err != nil {
		return err
	}

	// Register API cleanup on exit
	defer func(apiServer *http.Server) {
		_ = apiServer.Close()
	}(apiServer)

	// Skip TLS if not enabled
	if c.TLSCert == "" || c.TLSKey == "" {
		return apiServer.ListenAndServe()
	}

	return apiServer.ListenAndServeTLS(c.TLSCert, c.TLSKey)
}
