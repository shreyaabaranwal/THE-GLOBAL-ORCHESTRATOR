package workflow

import (
	"context"
	"log"
	"time"

	"github.com/shreyaabaranwal/gpo/internal/gitops"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

// ValidateStep checks the incoming request before anything touches Git.
type ValidateStep struct{}

func (ValidateStep) Name() string { return "validate" }
func (ValidateStep) Run(ctx context.Context) error {
	log.Println("  -> checking request against policy rules (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}

// GenerateManifestStep renders the values.yaml content for this deploy.
// It stores the rendered bytes on the struct so GitPushStep can use them.
type GenerateManifestStep struct {
	Req      models.DeployRequest
	Rendered []byte // filled in by Run()
}

func (s *GenerateManifestStep) Name() string { return "generate-manifest" }
func (s *GenerateManifestStep) Run(ctx context.Context) error {
	log.Println("  -> rendering helm values.yaml")
	s.Rendered = gitops.RenderHelmValues(s.Req.Version, s.Req.Replicas)
	return nil
}

// GitPushStep commits the rendered manifest to the GitOps repo.
type GitPushStep struct {
	Req          models.DeployRequest
	RepoPath     string
	GenerateStep *GenerateManifestStep // reads the rendered manifest from here
}

func (s *GitPushStep) Name() string { return "git-push" }
func (s *GitPushStep) Run(ctx context.Context) error {
	log.Println("  -> committing manifest to gitops repo")

	client := gitops.NewClient(s.RepoPath)
	relativePath := "charts/" + s.Req.Service + "/values.yaml"
	commitMsg := "deploy: " + s.Req.Service + " -> " + s.Req.Version

	return client.WriteAndCommit(relativePath, s.GenerateStep.Rendered, commitMsg)
}

// WaitForSyncStep polls ArgoCD until the app is Synced+Healthy.
// Still a stub — real ArgoCD integration comes in Phase 3b.
type WaitForSyncStep struct{}

func (WaitForSyncStep) Name() string { return "wait-for-argo-sync" }
func (WaitForSyncStep) Run(ctx context.Context) error {
	log.Println("  -> waiting for argocd sync (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}
