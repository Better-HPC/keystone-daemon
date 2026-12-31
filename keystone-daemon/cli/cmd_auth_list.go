package cli

import (
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/alecthomas/kong"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthListCmd defines the CLI for the `auth list` command.
type AuthListCmd struct{}

// Run defines the logic to execute when the cli command is called.
//
// Prints the records from the authentication key store as an aligned table
// containing each key's ID, creation time, expiration time, and description.
// Errors from reading the key store or writing to the output are returned.
func (c *AuthListCmd) Run(ctx *kong.Context, keys *auth.KeyStore) error {
	records, err := keys.List()
	if err != nil {
		return err
	}

	// Use a tabwriter to align output columns regardless of content length.
	table := tabwriter.NewWriter(ctx.Stdout, 0, 0, 2, ' ', 0)

	_, err = fmt.Fprintln(table, "ID\tCREATED\tEXPIRES\tDESCRIPTION")
	if err != nil {
		return err
	}

	for _, key := range records {
		expires := "(never)"
		if key.ExpiresAt != nil {
			expires = key.ExpiresAt.Format(time.RFC3339)
		}

		_, err = fmt.Fprintf(table, "%d\t%s\t%s\t%s\n",
			key.ID,
			key.CreatedAt.Format(time.RFC3339),
			expires,
			key.Description,
		)
		if err != nil {
			return err
		}
	}

	// Flush buffered output and propagate any write errors.
	return table.Flush()
}
