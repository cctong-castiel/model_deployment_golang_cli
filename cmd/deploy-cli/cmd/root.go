package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "deploy-cli",
	Short: "CLI for DEPLOY MR/MEC/Pipeline/Insight Calculation flows",
	Long:  "Trigger DEPLOY API flows programmatically. Run from the repository root where config/ and .env are located.",
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(mrCmd)
	rootCmd.AddCommand(mecCmd)
	rootCmd.AddCommand(pipelineCmd)
	rootCmd.AddCommand(e2eCmd)
	rootCmd.AddCommand(insightCalCmd)
}
