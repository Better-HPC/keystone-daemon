package cli

import (
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/alecthomas/kong"
	"gorm.io/gorm"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// Run creates an API key and writes the plaintext key to stdout.
func (c *AuthCreateCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	record, key, err := auth.Create(conn, c.Description, c.Expires)
	if err != nil {
		return err
	}

	// Status goes to stderr so stdout holds only the key for scripting
	fmt.Fprintf(ctx.Stderr, "Created API key %d. Store it securely; it cannot be shown again.\n", record.ID)
	fmt.Fprintln(ctx.Stdout, key)
	return nil
}

// Run writes a table of all API keys to stdout.
func (c *AuthListCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	keys, err := auth.List(conn)
	if err != nil {
		return err
	}

	now := time.Now()
	table := tabwriter.NewWriter(ctx.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tCREATED\tEXPIRES\tDESCRIPTION")
	for _, key := range keys {
		expires := "never"
		if key.ExpiresAt != nil {
			expires = key.ExpiresAt.Format(time.RFC3339)
			if !key.ExpiresAt.After(now) {
				expires += " (expired)"
			}
		}

		fmt.Fprintf(table, "%d\t%s\t%s\t%s\n", key.ID, key.CreatedAt.Format(time.RFC3339), expires, key.Description)
	}

	return table.Flush()
}

// Run deletes the API keys with the given IDs.
func (c *AuthDeleteCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	if err := auth.Delete(conn, c.IDs...); err != nil {
		return err
	}

	fmt.Fprintf(ctx.Stderr, "Deleted %d API key(s).\n", len(c.IDs))
	return nil
}
