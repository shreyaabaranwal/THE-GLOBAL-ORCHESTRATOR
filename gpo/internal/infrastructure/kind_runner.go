package infrastructure

import (
	"context"
	"fmt"
	"os/exec"
)

func ProvisionCluster(ctx context.Context, clusterName string) error {
	cmd := exec.CommandContext(ctx, "kind", "create", "cluster", "--name", clusterName)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kind create cluster failed: %w\noutput: %s", err, string(output))
	}

	fmt.Println(string(output))
	return nil
}

func DeleteCluster(ctx context.Context, clusterName string) error {
	cmd := exec.CommandContext(ctx, "kind", "delete", "cluster", "--name", clusterName)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kind delete cluster failed: %w\noutput: %s", err, string(output))
	}

	fmt.Println(string(output))
	return nil
}
