# repo-validator

Post-ship quality gate for [claude-code-factory](https://github.com/timholm/claude-code-factory). Clones every repo, builds it, runs tests, scores it 0-100, persists results to Postgres, and prunes the failures.

## Why This Exists

claude-code-factory ships repos autonomously. Some will be scaffolds with empty functions. Some will have broken imports. Some will lack tests entirely. Without a quality gate the GitHub account fills up with dead weight.

repo-validator runs after every factory cycle, validates every repo against four hard criteria, stores the scores in Postgres for trending, and archives or deletes anything below the threshold. It is the immune system for the factory pipeline.

## Scoring System (0-100)

Every repo is scored across four categories that sum to 100:

| Category | Max | Method | Details |
|---|---|---|---|
| **Compilation** | 30 | Build the repo | Tries `make build` first. Falls back to `go build`, `cargo check`, or `npm install` based on detected project files. No recognized build system = 5 points. |
| **Tests** | 30 | Find and run tests | Searches for `_test.go`, `_test.rs`, `.test.js`, `.test.ts`, `_test.py`, `test_*` files. Existence = 10 pts. Passing = 30 pts. |
| **README** | 20 | Analyze documentation | No README = 0. Under 5 non-empty lines = 5. 5+ lines = 10. Bonus for install/getting-started section (+5) and usage/examples section (+5). |
| **Code Quality** | 20 | Static analysis | Under 100 source LOC = 0. 100+ LOC = 10. No TODO/FIXME/PLACEHOLDER comments = +5. Has `.gitignore` = +3. Has LICENSE = +2. Excess TODOs (>10) = -5. |

The default pass/fail threshold is **50**. Repos below this are flagged for archival.

### Supported Languages

Build detection and test discovery work for:
- **Go** -- `go.mod` triggers `go build ./...` and `go test ./...`
- **Rust** -- `Cargo.toml` triggers `cargo check`
- **Node.js** -- `package.json` triggers `npm install --ignore-scripts`
- **Python** -- test file detection (`_test.py`, `test_*`)
- **Any language with a Makefile** -- `make build` and `make test`

Source line counting covers: `.go`, `.rs`, `.py`, `.js`, `.ts`, `.java`, `.c`, `.cpp`, `.h`, `.rb`, `.sh`, `.zig`, `.swift`

## Installation

```bash
go install github.com/timholm/repo-validator@latest
```

Or build from source:

```bash
git clone https://github.com/timholm/repo-validator.git
cd repo-validator
make build
# Binary at bin/repo-validator
```

Requirements: Go 1.22+, git, and optionally `gh` CLI (for prune commands).

## CLI Reference

### `validate` -- Score a single repo

```bash
repo-validator validate --repo owner/name
```

Clones the repo to a temp directory, runs all four scoring checks, prints the result, optionally saves to Postgres if `POSTGRES_URL` is set. Exits with code 1 if the score is below `MIN_SCORE`.

### `validate-all` -- Score every repo for a GitHub user

```bash
export GITHUB_TOKEN=ghp_...
export GITHUB_OWNER=timholm
repo-validator validate-all
```

Fetches the 100 most recently updated repos for the configured owner via the GitHub API (skipping forks and archived repos), validates each one, and stores all scores. Exits with code 1 if any repo fails.

### `scores` -- Query stored scores

```bash
export POSTGRES_URL=postgres://user:pass@host:5432/dbname
repo-validator scores
```

Prints a table of the most recent score for each repo from Postgres.

### `prune` -- Remove low-quality repos

```bash
# Preview what would be pruned
repo-validator prune --dry-run

# Archive repos below the threshold (default)
repo-validator prune

# Permanently delete instead of archiving
repo-validator prune --delete
```

Reads scores from Postgres, identifies repos below `MIN_SCORE`, and archives or deletes them via the `gh` CLI. Requires `POSTGRES_URL` and `GITHUB_TOKEN`.

### `serve` -- HTTP API server

```bash
repo-validator serve --port 8080
```

Starts an HTTP server exposing score data from Postgres.

## HTTP API

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Returns `{"status":"ok"}` |
| `GET` | `/scores` | Returns JSON array of latest score per repo |
| `GET` | `/scores/{owner}/{repo}` | Returns JSON object for a specific repo's latest score |

Response schema for score objects:

```json
{
  "name": "timholm/some-repo",
  "score": 85,
  "details_json": "{\"compilation\":{\"score\":30,\"max\":30,\"notes\":\"make build succeeded\"},\"tests\":{...},\"readme\":{...},\"code_quality\":{...}}",
  "validated_at": "2026-03-23T04:00:00Z"
}
```

## Configuration

All configuration is via environment variables. No config files.

| Variable | Default | Required For | Description |
|---|---|---|---|
| `GITHUB_TOKEN` | *(none)* | Private repos, `validate-all`, `prune` | GitHub personal access token |
| `GITHUB_OWNER` | `timholm` | -- | GitHub user or org whose repos to validate |
| `POSTGRES_URL` | *(none)* | `scores`, `prune`, `serve` | PostgreSQL connection string |
| `MIN_SCORE` | `50` | -- | Minimum passing score (0-100) |
| `CLONE_DIR` | `$TMPDIR` | -- | Directory for cloning repos during validation |

## Database

Scores are stored in a `repo_scores` table that is auto-created on first connection:

```sql
CREATE TABLE IF NOT EXISTS repo_scores (
    id            SERIAL PRIMARY KEY,
    name          TEXT NOT NULL,
    score         INTEGER NOT NULL,
    details_json  JSONB NOT NULL DEFAULT '{}',
    validated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(name, validated_at)
);
```

Indexes on `name` and `score` are created automatically.

## Deployment

### Kubernetes

The repo ships three K8s manifests in `deploy/`, all targeting the `factory` namespace:

**CronJobs** (`deploy/cronjob.yaml`):
- `repo-validator` -- Runs `validate-all` daily at 04:00 UTC (after the factory mirror cron at 03:00). 1 hour deadline, 2 retries.
- `repo-pruner` -- Runs `prune` weekly on Sunday at 05:00 UTC. 1 retry.

**API server** (`deploy/deployment.yaml` + `deploy/service.yaml`):
- Single-replica Deployment running `serve --port 8080`
- Readiness probe: `GET /health` every 10s (initial delay 2s)
- Liveness probe: `GET /health` every 30s (initial delay 5s)
- NodePort Service on port 30084

Required secrets in `factory` namespace:
- `github-credentials` with key `token`
- `postgres-credentials` with key `url`

```bash
# Deploy everything
kubectl apply -f deploy/

# Or use the Makefile
make deploy
```

### Docker

```bash
make docker    # Build image as ghcr.io/timholm/repo-validator:latest
make push      # Push to registry
```

The runtime image is Alpine-based and includes Go (needed to build cloned Go repos) and git.

## Architecture

```
main.go                              CLI (cobra): validate, validate-all, scores, prune, serve
internal/
  config/config.go                   Env-based config loading with defaults
  validator/
    validator.go                     Clone repos, orchestrate scoring, produce Result structs
    scorer.go                        4-category scoring engine (compile, test, readme, quality)
    pruner.go                        Archive/delete repos via gh CLI
  db/db.go                           Postgres persistence (auto-migration, CRUD)
  api/server.go                      HTTP API (health, scores, score-by-repo)
deploy/
  cronjob.yaml                       K8s CronJobs for daily validation + weekly pruning
  deployment.yaml                    K8s Deployment for the API server
  service.yaml                       K8s NodePort Service (port 30084)
```

### Data Flow

```
GitHub API                          Postgres
    |                                  ^
    v                                  |
validate-all --> clone --> score --> save
                   |
                   v
              temp directory
              (cleaned up after)

scores <-- read from Postgres
prune  <-- read scores --> gh archive/delete
serve  <-- read scores --> HTTP JSON responses
```

## Development

```bash
make build          # Compile to bin/repo-validator
make test           # Run all tests with -race -count=1
make lint           # go vet ./...
make clean          # Remove bin/ and tmp/
```

Tests use temporary directories with synthetic repo structures. No Postgres or GitHub connection required for unit tests.

## License

MIT
