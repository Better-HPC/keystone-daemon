package cli

import (
	"github.com/Better-HPC/keystone-daemon/auth"
)

// AuthDeleteCmd defines the `auth delete` command.
type AuthDeleteCmd struct {
	IDs []uint `arg:"" name:"id" help:"ID(s) of the API key(s) to delete."`
}

// Run defines the logic to execute when the cli command is called.
//
// Removes the specified keys from the authentication key store.
// Any errors from the key store are returned.
func (c *AuthDeleteCmd) Run(keys *auth.KeyStore) error {
	return keys.Delete(c.IDs...)
}
