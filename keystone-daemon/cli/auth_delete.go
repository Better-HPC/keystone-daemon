package cli

import (
	"github.com/alecthomas/kong"
	"gorm.io/gorm"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthDeleteCmd defines the `auth delete` command.
type AuthDeleteCmd struct {
	IDs []uint `arg:"" name:"id" help:"ID(s) of the API key(s) to delete."`
}

// Run deletes the API keys with the given IDs.
func (c *AuthDeleteCmd) Run(ctx *kong.Context, conn *gorm.DB) error {
	return auth.Delete(conn, c.IDs...)
}
