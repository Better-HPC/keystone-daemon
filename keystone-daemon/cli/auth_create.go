package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/alecthomas/kong"
	"gorm.io/gorm"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthCreateCmd defines the `auth create` command.
type AuthCreateCmd struct {
	Description string    `help:"Description of the API key." required:""`
	Expires     time.Time `help:"Expiration time in RFC 3339 format (e.g. 2027-01-01T00:00:00Z)." placeholder:"DATETIME"`
}

// Validate ensures user-provided arguments are valid.
func (c *AuthCreateCmd) Validate() error {
	now := time.Now().UTC()
	if !c.Expires.IsZero() && !c.Expires.After(now) {
		return errors.New("expiration times must be in the future")
	}

	return nil
}

// Run creates an API key and writes the plaintext value to stdout.
func (c *AuthCreateCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	record, key, err := auth.Create(conn, c.Description, c.Expires)
	if err != nil {
		return err
	}

	// Status goes to stderr so stdout holds only the API key.
	_, err = fmt.Fprintf(ctx.Stderr, "Created API key #%d. The key cannot be retrieved again.\n", record.ID)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(ctx.Stdout, key)
	if err != nil {
		return err
	}

	return nil
}
