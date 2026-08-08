// Package gitops writes deployment manifests to the GitOps repo and
// commits the change. This is the ONLY layer that touches the
// gitops repo — ArgoCD (or a human) watches that repo separately.
package gitops

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Client points at a local gitops repo checkout on disk.
type Client struct {
	RepoPath string
}

func NewClient(repoPath string) *Client {
	return &Client{RepoPath: repoPath}
}

// WriteAndCommit writes content to relativePath inside the repo,
// then runs `git add` + `git commit` for that change.
func (c *Client) WriteAndCommit(relativePath string, content []byte, commitMessage string) error {
	fullPath := filepath.Join(c.RepoPath, relativePath)

	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		return fmt.Errorf("writing manifest file: %w", err)
	}

	if err := c.runGit("add", relativePath); err != nil {
		return err
	}

	if err := c.runGit("commit", "-m", commitMessage); err != nil {
		return err
	}

	if err := c.runGit("push"); err != nil {
		return err
	}

	return nil
}

// runGit runs a git command with c.RepoPath as the working directory.
func (c *Client) runGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.RepoPath

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %v failed: %w\noutput: %s", args, err, string(output))
	}
	return nil
}