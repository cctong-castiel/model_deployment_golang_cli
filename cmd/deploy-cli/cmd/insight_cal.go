package cmd

import (
	"deploy_template/internal/cli"
	"strconv"

	"github.com/spf13/cobra"
)

var insightCalCmd = &cobra.Command{
	Use:     "insight-cal <mrId> <projectEnv> <region>",
	Short:   "Trigger insight calculation for each business unit",
	Long:    "Uses INSIGHT_CAL_CLIENT_ID_<ENV> and INSIGHT_CAL_CLIENT_SECRET_<ENV> from .env, where ENV is DEV, UAT, or PROD matching projectEnv.",
	Example: "  deploy-cli insight-cal 2222 dev asia\n  deploy-cli insight-cal 2222 uat asia\n  deploy-cli insight-cal 2222 prod asia",
	Args:    cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		mr, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		return cli.RunInsightCal(mr, args[1], args[2])
	},
}
