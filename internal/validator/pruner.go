package validator

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/timholm/repo-validator/internal/config"
)

type Pruner struct {
	cfg *config.Config
}

func NewPruner(cfg *config.Config) *Pruner {
	return &Pruner{cfg: cfg}
}

// Prune archives or deletes a repo via the gh CLI.
func (p *Pruner) Prune(ctx context.Context, repo string, deleteMode bool) error {
	if deleteMode {
		return p.deleteRepo(ctx, repo)
	}
	return p.archiveRepo(ctx, repo)
}

func (p *Pruner) archiveRepo(ctx context.Context, repo string) error {
	cmd := exec.CommandContext(ctx, "gh", "repo", "archive", repo, "--yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("archive %s failed: %w: %s", repo, err, string(out))
	}
	return nil
}

func (p *Pruner) deleteRepo(ctx context.Context, repo string) error {
	cmd := exec.CommandContext(ctx, "gh", "repo", "delete", repo, "--yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("delete %s failed: %w: %s", repo, err, string(out))
	}
	return nil
}
