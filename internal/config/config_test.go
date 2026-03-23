package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("MIN_SCORE")
	os.Unsetenv("GITHUB_OWNER")
	os.Unsetenv("CLONE_DIR")
	os.Unsetenv("GITHUB_TOKEN")
	os.Unsetenv("POSTGRES_URL")

	cfg := Load()

	if cfg.MinScore != 50 {
		t.Errorf("expected default MinScore 50, got %d", cfg.MinScore)
	}
	if cfg.GitHubOwner != "timholm" {
		t.Errorf("expected default GitHubOwner 'timholm', got %s", cfg.GitHubOwner)
	}
	if cfg.PostgresURL != "" {
		t.Errorf("expected empty PostgresURL, got %s", cfg.PostgresURL)
	}
	if cfg.GitHubToken != "" {
		t.Errorf("expected empty GitHubToken, got %s", cfg.GitHubToken)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("MIN_SCORE", "75")
	t.Setenv("GITHUB_OWNER", "testuser")
	t.Setenv("GITHUB_TOKEN", "ghp_test123")
	t.Setenv("POSTGRES_URL", "postgres://localhost/test")
	t.Setenv("CLONE_DIR", "/tmp/test-clones")

	cfg := Load()

	if cfg.MinScore != 75 {
		t.Errorf("expected MinScore 75, got %d", cfg.MinScore)
	}
	if cfg.GitHubOwner != "testuser" {
		t.Errorf("expected GitHubOwner 'testuser', got %s", cfg.GitHubOwner)
	}
	if cfg.GitHubToken != "ghp_test123" {
		t.Errorf("expected GitHubToken 'ghp_test123', got %s", cfg.GitHubToken)
	}
	if cfg.PostgresURL != "postgres://localhost/test" {
		t.Errorf("expected PostgresURL, got %s", cfg.PostgresURL)
	}
	if cfg.CloneDir != "/tmp/test-clones" {
		t.Errorf("expected CloneDir '/tmp/test-clones', got %s", cfg.CloneDir)
	}
}

func TestLoadInvalidMinScore(t *testing.T) {
	t.Setenv("MIN_SCORE", "notanumber")
	cfg := Load()
	if cfg.MinScore != 50 {
		t.Errorf("expected default MinScore 50 for invalid input, got %d", cfg.MinScore)
	}
}

func TestLoadMinScoreOutOfRange(t *testing.T) {
	t.Setenv("MIN_SCORE", "150")
	cfg := Load()
	if cfg.MinScore != 50 {
		t.Errorf("expected default MinScore 50 for out-of-range input, got %d", cfg.MinScore)
	}
}
