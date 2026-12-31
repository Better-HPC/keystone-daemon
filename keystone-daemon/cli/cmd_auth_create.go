package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/alecthomas/kong"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthCreateCmd defines the `auth create` command.
type AuthCreateCmd struct {
	Description string    `help:"Description of the API key's purpose."`
	Expires     time.Time `help:"Expiration time (e.g. 2027-01-01T00:00:00Z)." placeholder:"DATETIME"`
}

// Validate checks user-provided arguments are valid and returns any errors.
//
// Arguments are validated against the following conditions:
//   - The expiration time is omitted or is in the future.
func (c *AuthCreateCmd) Validate() error {
	now := time.Now().UTC()
	if !c.Expires.IsZero() && !c.Expires.After(now) {
		return errors.New("expiration times must be in the future")
	}

	return nil
}

// Run defines the logic to execute when the cli command is called.
//
// Stores a new API key with the given description and expiration time. A status
// message containing the key ID is written to stderr, leaving only the key on
// stdout. Errors from creating the key or writing the output are returned.
func (c *AuthCreateCmd) Run(ctx *kong.Context, keys *auth.KeyStore) error {
	// Create a new key and automatically persist it to storage
	record, key, err := keys.Create(c.Description, c.Expires)
	if err != nil {
		return err
	}

	// Display status messages on STDERR so stdout only contains the API key.
	_, err = fmt.Fprintf(ctx.Stderr, "Created API key #%d. The key cannot be retrieved again.\n", record.ID)
	if err != nil {
		return err
	}

	// Display the auth token on STDOUT
	_, err = fmt.Fprintln(ctx.Stdout, key)
	if err != nil {
		return err
	}

	return nil
}
