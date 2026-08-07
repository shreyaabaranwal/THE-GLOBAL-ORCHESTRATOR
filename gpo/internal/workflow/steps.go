package workflow

import (
	"context"
	"log"
	"time"
)

type ValidateStep struct{}

func (ValidateStep) Name() string { return "validate" }
func (ValidateStep) Run(ctx context.Context) error {
	log.Println("  -> checking request against policy rules (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}

type GenerateManifestStep struct{}

func (GenerateManifestStep) Name() string { return "generate-manifest" }
func (GenerateManifestStep) Run(ctx context.Context) error {
	log.Println("  -> rendering helm values.yaml (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}

type GitPushStep struct{}

func (GitPushStep) Name() string { return "git-push" }
func (GitPushStep) Run(ctx context.Context) error {
	log.Println("  -> committing manifest to gitops repo (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}

type WaitForSyncStep struct{}

func (WaitForSyncStep) Name() string { return "wait-for-argo-sync" }
func (WaitForSyncStep) Run(ctx context.Context) error {
	log.Println("  -> waiting for argocd sync (stub)")
	time.Sleep(200 * time.Millisecond)
	return nil
}