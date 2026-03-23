# repo-validator

Post-ship quality validator for [claude-code-factory](https://github.com/timholm/claude-code-factory) repos. Clones, builds, tests, scores, and flags low-quality repos for removal.

## Why

The factory ships repos autonomously. Some will be scaffolds, some will be incomplete, some will be broken. This tool runs after every ship cycle, validates each repo, and prunes the ones that don't meet the bar.

## Scoring (0-100)

| Category       | Max Points | What it checks                                          |
|----------------|------------|---------------------------------------------------------|
| Compilation    | 30         | `make build` or native build (go/cargo/npm) succeeds    |
| Tests          | 30         | Test files exist (10pts) + tests pass (20pts)           |
| README         | 20         | Exists (5pts) + length (5pts) + install/usage sections  |
| Code Quality   | 20         | >100 LOC (10pts) + no placeholder TODOs + gitignore + license |

Repos scoring below 50 get flagged for archival/deletion.

## Installation

```bash
go install github.com/timholm/repo-validator@latest
```

Or build from source:

```bash
git clone https://github.com/timholm/repo-validator.git
cd repo-validator
make build
```

## Usage

### Validate a single repo

```bash
repo-validator validate --repo timholm/some-repo
```

### Validate all repos for a GitHub user

```bash
export GITHUB_TOKEN=ghp_...
repo-validator validate-all
```

### View scores from the database

```bash
export POSTGRES_URL=postgres://user:pass@host/dbname
repo-validator scores
```

### Prune low-quality repos

```bash
# Dry run first
repo-validator prune --dry-run

# Archive repos below threshold
repo-validator prune

# Delete instead of archive
repo-validator prune --delete
```

### HTTP API

```bash
repo-validator serve --port 8080
```

Endpoints:
- `GET /health` - Health check
- `GET /scores` - All latest scores
- `GET /scores/:owner/:repo` - Score for a specific repo

## Configuration

All via environment variables:

| Variable       | Default   | Description                        |
|----------------|-----------|------------------------------------|
| `GITHUB_TOKEN` | (none)    | GitHub personal access token       |
| `GITHUB_OWNER` | `timholm` | GitHub user/org to validate        |
| `POSTGRES_URL` | (none)    | PostgreSQL connection string       |
| `MIN_SCORE`    | `50`      | Minimum passing score (0-100)      |
| `CLONE_DIR`    | `$TMPDIR` | Directory for cloning repos        |

## Deployment

Runs on the factory K8s namespace with three components:

```bash
# Deploy everything: CronJobs + API server + Service
kubectl apply -f deploy/

# Or individually:
kubectl apply -f deploy/cronjob.yaml      # Daily validator + weekly pruner
kubectl apply -f deploy/deployment.yaml    # API server
kubectl apply -f deploy/service.yaml       # NodePort 30084
```

- **repo-validator CronJob**: daily at 04:00 UTC (after mirror cron)
- **repo-pruner CronJob**: weekly on Sunday at 05:00 UTC
- **API server**: Deployment with health/liveness probes, exposed on NodePort 30084

## Database Schema

```sql
CREATE TABLE repo_scores (
    id            SERIAL PRIMARY KEY,
    name          TEXT NOT NULL,
    score         INTEGER NOT NULL,
    details_json  JSONB NOT NULL DEFAULT '{}',
    validated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(name, validated_at)
);
```

## Architecture

```
main.go                          CLI entry point (cobra)
internal/
  config/config.go               Environment-based configuration
  validator/
    validator.go                  Clone + orchestrate validation
    scorer.go                     Scoring logic (compile, test, readme, code quality)
    pruner.go                     Archive/delete via gh CLI
  db/db.go                       Postgres persistence
  api/server.go                  HTTP API for scores
deploy/
  cronjob.yaml                   K8s CronJobs (daily validation + weekly pruning)
  deployment.yaml                API server Deployment with health probes
  service.yaml                   NodePort Service (port 30084)
```
