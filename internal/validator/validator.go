package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/timholm/repo-validator/internal/config"
)

type Result struct {
	Repo        string         `json:"repo"`
	Score       int            `json:"score"`
	Details     ScoreBreakdown `json:"details"`
	ValidatedAt time.Time      `json:"validated_at"`
}

func (r *Result) DetailsJSON() string {
	b, _ := json.Marshal(r.Details)
	return string(b)
}

type Validator struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Validator {
	return &Validator{cfg: cfg}
}

func (v *Validator) Validate(ctx context.Context, repo string) (*Result, error) {
	dir, err := v.cloneRepo(ctx, repo)
	if err != nil {
		return &Result{
			Repo:        repo,
			Score:       0,
			Details:     ScoreBreakdown{Compilation: Detail{Score: 0, Max: 30, Notes: "clone failed: " + err.Error()}},
			ValidatedAt: time.Now().UTC(),
		}, nil
	}
	defer os.RemoveAll(dir)

	scorer := &Scorer{dir: dir}
	breakdown := scorer.Score(ctx)

	total := breakdown.Compilation.Score + breakdown.Tests.Score +
		breakdown.Readme.Score + breakdown.CodeQuality.Score

	return &Result{
		Repo:        repo,
		Score:       total,
		Details:     breakdown,
		ValidatedAt: time.Now().UTC(),
	}, nil
}

func (v *Validator) cloneRepo(ctx context.Context, repo string) (string, error) {
	dir := filepath.Join(v.cfg.CloneDir, "repo-validator-"+filepath.Base(repo))
	os.RemoveAll(dir)

	cloneURL := fmt.Sprintf("https://github.com/%s.git", repo)
	if v.cfg.GitHubToken != "" {
		cloneURL = fmt.Sprintf("https://%s@github.com/%s.git", v.cfg.GitHubToken, repo)
	}

	cmd := exec.CommandContext(ctx, "git", "clone", "--depth=1", cloneURL, dir)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%w: %s", err, string(out))
	}
	return dir, nil
}

// ListRepos returns all public repos for the configured GitHub owner.
func (v *Validator) ListRepos(ctx context.Context) ([]string, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/repos?per_page=100&type=owner&sort=updated", v.cfg.GitHubOwner)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if v.cfg.GitHubToken != "" {
		req.Header.Set("Authorization", "Bearer "+v.cfg.GitHubToken)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github API returned %d", resp.StatusCode)
	}

	var repos []struct {
		FullName string `json:"full_name"`
		Fork     bool   `json:"fork"`
		Archived bool   `json:"archived"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, fmt.Errorf("decoding github response: %w", err)
	}

	var names []string
	for _, r := range repos {
		if r.Fork || r.Archived {
			continue
		}
		// Only include repos under the configured owner
		if strings.HasPrefix(r.FullName, v.cfg.GitHubOwner+"/") {
			names = append(names, r.FullName)
		}
	}
	return names, nil
}
