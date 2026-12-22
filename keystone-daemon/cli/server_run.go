package cli

import (
	"fmt"
	"time"
)

// ServeCmd defines the `serve` command.
type ServerRunCmd struct {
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
func (c *ServerRunCmd) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("the server port must be between 1 and 65535 (got %d)", c.Port)
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("the server timeout must be greater than zero (got %s)", c.Timeout)
	}

	return nil
}
