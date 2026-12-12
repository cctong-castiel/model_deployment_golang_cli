package cmd

import (
	"deploy_template/internal/cli"

	"github.com/spf13/cobra"
)

var e2eCmd = &cobra.Command{
	Use:     "e2e <task> <projectEnv> <region>",
	Short:   "Run end-to-end MR -> MEC -> Pipeline flow",
	Example: "  deploy-cli e2e general dev asia",
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		return cli.RunE2E(args[0], args[1], args[2])
	},
}
