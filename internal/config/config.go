package config

import (
	"os"
	"strconv"
)

type Config struct {
	GitHubToken string
	GitHubOwner string
	PostgresURL string
	MinScore    int
	CloneDir    string
}

func Load() *Config {
	minScore := 50
	if v := os.Getenv("MIN_SCORE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 100 {
			minScore = n
		}
	}

	owner := os.Getenv("GITHUB_OWNER")
	if owner == "" {
		owner = "timholm"
	}

	cloneDir := os.Getenv("CLONE_DIR")
	if cloneDir == "" {
		cloneDir = os.TempDir()
	}

	return &Config{
		GitHubToken: os.Getenv("GITHUB_TOKEN"),
		GitHubOwner: owner,
		PostgresURL: os.Getenv("POSTGRES_URL"),
		MinScore:    minScore,
		CloneDir:    cloneDir,
	}
}
