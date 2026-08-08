package commands

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gpo",
	Short: "GPO - Global Platform Orchestrator CLI",
	Long:  `GPO CLI talks to the control plane over HTTP to deploy, rollback, and check status of services.`,
}

func Execute() error {
	rootCmd.AddCommand(deployCmd)
    rootCmd.AddCommand(infraCmd)

	return rootCmd.Execute()
}