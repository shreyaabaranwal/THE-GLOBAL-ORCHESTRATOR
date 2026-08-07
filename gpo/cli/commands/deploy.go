package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shreyaabaranwal/gpo/cli/client"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

var (
	deployRegion   string
	deployReplicas int
	deployVersion  string
	deployServer   string
)

var deployCmd = &cobra.Command{
	Use:   "deploy [service]",
	Short: "Deploy a service via the control plane",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		service := args[0]

		req := models.DeployRequest{
			Service:  service,
			Region:   deployRegion,
			Replicas: deployReplicas,
			Version:  deployVersion,
		}

		c := client.New(deployServer)
		result, err := c.Deploy(req)
		if err != nil {
			return fmt.Errorf("deploy failed: %w", err)
		}

		fmt.Printf("deploy %s: status=%s\n", service, result["status"])
		return nil
	},
}

func init() {
	deployCmd.Flags().StringVar(&deployRegion, "region", "us-east-1", "target region")
	deployCmd.Flags().IntVar(&deployReplicas, "replicas", 1, "number of replicas")
	deployCmd.Flags().StringVar(&deployVersion, "version", "latest", "image version/tag")
	deployCmd.Flags().StringVar(&deployServer, "server", "http://localhost:8080", "control plane API address")
}