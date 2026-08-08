package deploy

import (
	"context"

	"github.com/shreyaabaranwal/gpo/internal/workflow"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

// GitOpsRepoPath is where the local gitops repo lives on disk.
// TODO: move this to config once we have more settings like this.
const GitOpsRepoPath = "../gpo-gitops-repo"

func StartDeploy(ctx context.Context, req models.DeployRequest) error {
	genStep := &workflow.GenerateManifestStep{Req: req}

	wf := &workflow.Workflow{
		ID: "deploy-" + req.Service,
		Steps: []workflow.Step{
			workflow.ValidateStep{},
			genStep,
			&workflow.GitPushStep{
				Req:          req,
				RepoPath:     GitOpsRepoPath,
				GenerateStep: genStep,
			},
			workflow.WaitForSyncStep{},
		},
	}
	engine := workflow.NewEngine()
	return engine.Run(ctx, wf)
}