package cli

import (
	"github.com/spf13/cobra"
)

// AuthCreateOptions holds the parsed arguments for the auth create command.
type AuthCreateOptions struct {
	Description string
	Name        string
}

// AuthDeleteOptions holds the parsed arguments for the auth delete command.
type AuthDeleteOptions struct {
	ID string
}

// AuthListOptions holds the parsed arguments for the auth list command.
type AuthListOptions struct{}

// newAuthCommand builds the auth command group and its subcommands.
func newAuthCommand(inv *Invocation) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication credentials",
	}

	cmd.AddCommand(
		newAuthCreateCommand(inv),
		newAuthListCommand(inv),
		newAuthDeleteCommand(inv),
	)

	return cmd
}

// newAuthCreateCommand builds the command for creating a new credential.
func newAuthCreateCommand(inv *Invocation) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new credential",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			inv.Command = CommandAuthCreate
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&inv.AuthCreate.Name, "name", "", "name of the credential (required)")
	flags.StringVar(&inv.AuthCreate.Description, "description", "", "description of the credential (required)")

	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("description")

	return cmd
}

// newAuthListCommand builds the command for listing existing credentials.
func newAuthListCommand(inv *Invocation) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List existing credentials",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			inv.Command = CommandAuthList
		},
	}
}

// newAuthDeleteCommand builds the command for deleting a credential by ID.
func newAuthDeleteCommand(inv *Invocation) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a credential",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			inv.Command = CommandAuthDelete
			inv.AuthDelete.ID = args[0]
		},
	}
}
