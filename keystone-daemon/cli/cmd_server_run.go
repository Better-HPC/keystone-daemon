package cli

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Better-HPC/keystone-daemon/auth"
	"github.com/Better-HPC/keystone-daemon/config"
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
	Timeout   time.Duration `help:"HTTP timeout for incoming API requests." default:"30s" group:"request"`
	RateLimit int           `help:"Maximum number of requests per client per second (0 disables)." default:"20" group:"request"`
}

// Validate checks user-provided arguments are valid and returns any errors.
//
// Arguments are validated against the following conditions:
//   - The request timeout is greater than zero.
//   - The rate limit is not negative.
func (c *ServerRunCmd) Validate() error {
	if c.Timeout <= 0 {
		return fmt.Errorf("the server timeout must be greater than zero (got %s)", c.Timeout)
	}

	if c.RateLimit < 0 {
		return fmt.Errorf("the rate limit must not be negative (got %d)", c.RateLimit)
	}

	return nil
}

// Run defines the logic to execute when the cli command is called.
//
// Creates an API server and serves requests until the server is forcibly
// terminated. HTTPS is used when both a TLS certificate and key are provided.
// Plain HTTP is used otherwise.
func (c *ServerRunCmd) Run(config config.Config, keys *auth.KeyStore) error {
	// Initialize the API server
	apiServer, err := server.NewServer(c.Address, config.Handlers, config.Name, config.Version, c.Timeout, c.RateLimit, keys)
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
