package deploy

import (
	"context"
	"os"

	"github.com/shreyaabaranwal/gpo/internal/workflow"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

// GitOpsRepoPath is where the local gitops repo lives on disk.
// Defaults to "../gpo-gitops-repo" for local (non-containerized) runs.
// Override with the GPO_GITOPS_REPO env var when running in Docker
// or Kubernetes (e.g. GPO_GITOPS_REPO=/gpo-gitops-repo).
func gitOpsRepoPath() string {
	if v := os.Getenv("GPO_GITOPS_REPO"); v != "" {
		return v
	}
	return "../gpo-gitops-repo"
}

func StartDeploy(ctx context.Context, req models.DeployRequest) error {
	genStep := &workflow.GenerateManifestStep{Req: req}

	wf := &workflow.Workflow{
		ID: "deploy-" + req.Service,
		Steps: []workflow.Step{
			workflow.ValidateStep{},
			genStep,
			&workflow.GitPushStep{
				Req:          req,
				RepoPath:     gitOpsRepoPath(),
				GenerateStep: genStep,
			},
			workflow.WaitForSyncStep{},
		},
	}
	engine := workflow.NewEngine()
	return engine.Run(ctx, wf)
}