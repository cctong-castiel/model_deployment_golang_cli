package cmd

import (
	"dsia_template/internal/cli"

	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:     "login <projectEnv> <region>",
	Short:   "Sign in via the DSIA website and save tokens to .env",
	Long:    "Opens the DSIA website in your browser for corporate SSO. After login, paste the tokens from your DSIA session into the local helper page to save ACCESS_TOKEN and REFRESH_TOKEN to .env.",
	Example: "  dsia-cli login dev asia",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.RunLogin(args[0], args[1])
	},
}
