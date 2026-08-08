package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shreyaabaranwal/gpo/internal/infrastructure"
)

var infraClusterName string

var infraCmd = &cobra.Command{
	Use:   "infra",
	Short: "Manage local/cloud infrastructure",
}

var infraDeployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Provision a Kubernetes cluster (Kind locally)",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("provisioning cluster %q...\n", infraClusterName)
		if err := infrastructure.ProvisionCluster(context.Background(), infraClusterName); err != nil {
			return fmt.Errorf("infra deploy failed: %w", err)
		}
		fmt.Println("cluster is ready.")
		return nil
	},
}

var infraDestroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Tear down the cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("deleting cluster %q...\n", infraClusterName)
		if err := infrastructure.DeleteCluster(context.Background(), infraClusterName); err != nil {
			return fmt.Errorf("infra destroy failed: %w", err)
		}
		fmt.Println("cluster deleted.")
		return nil
	},
}

func init() {
	infraCmd.PersistentFlags().StringVar(&infraClusterName, "name", "gpo-dev", "cluster name")
	infraCmd.AddCommand(infraDeployCmd)
	infraCmd.AddCommand(infraDestroyCmd)
}