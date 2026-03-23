package validator

import (
	"context"
	"testing"

	"github.com/timholm/repo-validator/internal/config"
)

func TestValidate_PublicRepo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	cfg := &config.Config{
		GitHubOwner: "timholm",
		CloneDir:    t.TempDir(),
	}

	v := New(cfg)
	result, err := v.Validate(context.Background(), "timholm/repo-validator")
	if err != nil {
		t.Fatalf("validate failed: %v", err)
	}

	if result.Repo != "timholm/repo-validator" {
		t.Errorf("expected repo name 'timholm/repo-validator', got %s", result.Repo)
	}

	t.Logf("Score: %d/100", result.Score)
	t.Logf("Compilation: %d/%d - %s", result.Details.Compilation.Score, result.Details.Compilation.Max, result.Details.Compilation.Notes)
	t.Logf("Tests: %d/%d - %s", result.Details.Tests.Score, result.Details.Tests.Max, result.Details.Tests.Notes)
	t.Logf("README: %d/%d - %s", result.Details.Readme.Score, result.Details.Readme.Max, result.Details.Readme.Notes)
	t.Logf("Code Quality: %d/%d - %s", result.Details.CodeQuality.Score, result.Details.CodeQuality.Max, result.Details.CodeQuality.Notes)
}

func TestValidate_NonexistentRepo(t *testing.T) {
	cfg := &config.Config{
		GitHubOwner: "timholm",
		CloneDir:    t.TempDir(),
	}

	v := New(cfg)
	result, err := v.Validate(context.Background(), "timholm/this-repo-definitely-does-not-exist-12345")
	if err != nil {
		t.Fatalf("expected no error (graceful handling), got: %v", err)
	}

	if result.Score != 0 {
		t.Errorf("expected score 0 for nonexistent repo, got %d", result.Score)
	}
}

func TestDetailsJSON(t *testing.T) {
	r := &Result{
		Repo:  "test/repo",
		Score: 50,
		Details: ScoreBreakdown{
			Compilation: Detail{Score: 30, Max: 30, Notes: "ok"},
			Tests:       Detail{Score: 10, Max: 30, Notes: "partial"},
			Readme:      Detail{Score: 5, Max: 20, Notes: "short"},
			CodeQuality: Detail{Score: 5, Max: 20, Notes: "few lines"},
		},
	}

	j := r.DetailsJSON()
	if j == "" {
		t.Error("DetailsJSON returned empty string")
	}
	if len(j) < 10 {
		t.Errorf("DetailsJSON too short: %s", j)
	}
}
