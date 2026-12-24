package cli

import (
	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthDeleteCmd defines the `auth delete` command.
type AuthDeleteCmd struct {
	IDs []uint `arg:"" name:"id" help:"ID(s) of the API key(s) to delete."`
}

// Run deletes the API keys with the given IDs.
func (c *AuthDeleteCmd) Run(keys *auth.KeyStore) error {
	return keys.Delete(c.IDs...)
}
