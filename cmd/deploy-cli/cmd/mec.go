package cmd

import (
	"deploy_template/internal/cli"
	"strconv"

	"github.com/spf13/cobra"
)

var mecCmd = &cobra.Command{
	Use:     "mec <mrId> <projectEnv> <region>",
	Short:   "Create Model Execution Configs (MEC) for each business unit",
	Example: "  deploy-cli mec 2103 dev asia",
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		mr, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		return cli.RunMEC(mr, args[1], args[2])
	},
}
