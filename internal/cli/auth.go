package cli

import (
	"github.com/spf13/cobra"
)

// authCreateOptions holds the parsed arguments for the auth create command.
type authCreateOptions struct {
	description string
	name        string
}

// newAuthCommand builds the auth command group and its subcommands.
func newAuthCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication credentials",
	}

	cmd.AddCommand(
		newAuthCreateCommand(),
		newAuthListCommand(),
		newAuthDeleteCommand(),
	)

	return cmd
}

// newAuthCreateCommand builds the command for creating a new credential.
func newAuthCreateCommand() *cobra.Command {
	opts := &authCreateOptions{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new credential",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.name, "name", "", "name of the credential (required)")
	flags.StringVar(&opts.description, "description", "", "description of the credential (required)")

	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("description")

	return cmd
}

// newAuthListCommand builds the command for listing existing credentials.
func newAuthListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List existing credentials",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
}

// newAuthDeleteCommand builds the command for deleting a credential by ID.
func newAuthDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
}
