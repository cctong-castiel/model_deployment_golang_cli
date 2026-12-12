package cmd

import (
	"deploy_template/internal/cli"

	"github.com/spf13/cobra"
)

var pipelineMecIDs string

var pipelineCmd = &cobra.Command{
	Use:     "pipeline <projectEnv> <region>",
	Short:   "Trigger pipeline runs for existing MEC IDs",
	Example: "  deploy-cli pipeline --mecIDs 29333 dev eu",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ids, err := cli.ParseMecIDs(pipelineMecIDs)
		if err != nil {
			return err
		}
		return cli.RunPipeline(ids, args[0], args[1])
	},
}

func init() {
	pipelineCmd.Flags().StringVar(&pipelineMecIDs, "mecIDs", "", "comma-separated MEC IDs (required)")
	_ = pipelineCmd.MarkFlagRequired("mecIDs")
}
