# CLAUDE.md

## What is this?

repo-validator is a post-ship quality gate for claude-code-factory. It clones GitHub repos, builds them, runs tests, and scores them 0-100. Repos below 50 get flagged for archival or deletion.

## Build and test

```bash
make build    # compiles to bin/repo-validator
make test     # runs all tests with race detection
make lint     # go vet
```

## Architecture

- `main.go` - Cobra CLI with subcommands: validate, validate-all, scores, prune, serve
- `internal/config/` - Env-based config (GITHUB_TOKEN, POSTGRES_URL, MIN_SCORE, GITHUB_OWNER)
- `internal/validator/validator.go` - Clones repos, orchestrates scoring
- `internal/validator/scorer.go` - 4-category scoring: compilation (30), tests (30), README (20), code quality (20)
- `internal/validator/pruner.go` - Archives or deletes repos via `gh` CLI
- `internal/db/db.go` - Postgres persistence for repo_scores table
- `internal/api/server.go` - HTTP API: GET /health, GET /scores, GET /scores/:repo

## Key design decisions

- Scoring is deterministic and filesystem-based (no external APIs beyond clone)
- Supports Go, Rust, Node.js, Python projects automatically
- Pruner uses `gh` CLI for safety (respects auth, rate limits)
- CronJob runs daily at 04:00 UTC, after factory mirror at 03:00

## Environment variables

- GITHUB_TOKEN - Required for private repos and API calls
- POSTGRES_URL - Required for scores/prune/serve commands
- GITHUB_OWNER - Defaults to "timholm"
- MIN_SCORE - Defaults to 50
- CLONE_DIR - Defaults to system temp dir
