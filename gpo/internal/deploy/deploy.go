package deploy

import (
	"context"

	"github.com/shreyaabaranwal/gpo/internal/workflow"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

func StartDeploy(ctx context.Context, req models.DeployRequest) error {
	wf := &workflow.Workflow{
		ID: "deploy-" + req.Service,
		Steps: []workflow.Step{
			workflow.ValidateStep{},
			workflow.GenerateManifestStep{},
			workflow.GitPushStep{},
			workflow.WaitForSyncStep{},
		},
	}
	engine := workflow.NewEngine()
	return engine.Run(ctx, wf)
}