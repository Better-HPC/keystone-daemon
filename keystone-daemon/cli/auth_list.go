package cli

import (
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/alecthomas/kong"
	"gorm.io/gorm"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthListCmd defines the `auth list` command.
type AuthListCmd struct{}

// Run writes a table of all API keys to stdout.
func (c *AuthListCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	keys, err := auth.List(conn)
	if err != nil {
		return err
	}

	// Use a tabwriter to align output columns regardless of content length.
	table := tabwriter.NewWriter(ctx.Stdout, 0, 0, 2, ' ', 0)

	_, err = fmt.Fprintln(table, "ID\tCREATED\tEXPIRES\tDESCRIPTION")
	if err != nil {
		return err
	}

	for _, key := range keys {
		_, err = fmt.Fprintf(table, "%d\t%s\t%s\t%s\n",
			key.ID,
			key.CreatedAt.Format(time.RFC3339),
			key.ExpiresAt.Format(time.RFC3339),
			key.Description,
		)
		if err != nil {
			return err
		}
	}

	// Flush buffered output and propagate any write errors.
	return table.Flush()
}
