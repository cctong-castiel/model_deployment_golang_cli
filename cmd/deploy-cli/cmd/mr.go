package cmd

import (
	"deploy_template/internal/cli"

	"github.com/spf13/cobra"
)

var mrCmd = &cobra.Command{
	Use:     "mr <task> <projectEnv> <region>",
	Short:   "Create a Model Registration (MR)",
	Example: "  deploy-cli mr general dev asia",
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.RunMR(args[0], args[1], args[2])
	},
}
