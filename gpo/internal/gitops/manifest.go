package gitops

import "fmt"

// RenderHelmValues produces the values.yaml content for a service
// deploy — this is the exact content that gets committed to Git.
func RenderHelmValues(version string, replicas int) []byte {
	return []byte(fmt.Sprintf("image:\n  version: %s\nreplicaCount: %d\n", version, replicas))
}