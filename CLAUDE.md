# CLAUDE.md

Instructions for Claude Code agents working on this repository.

## Project Identity

repo-validator is the quality gate for the claude-code-factory autonomous software pipeline. It clones GitHub repos, builds them, runs tests, and assigns a score from 0-100. Repos below the threshold (default 50) get archived or deleted. It runs as a CLI tool and as K8s CronJobs in the `factory` namespace.

## Build and Test

```bash
make build          # Compiles to bin/repo-validator
make test           # All tests, -race -count=1
make lint           # go vet ./...
make clean          # Remove bin/ and tmp/
make docker         # Build container image
make deploy         # kubectl apply -f deploy/
```

Tests require no external services -- they use temp directories with synthetic file structures. Never skip the `-race` flag.

## Project Structure

```
main.go                              Cobra CLI entry point -- all 5 subcommands defined here
internal/
  config/config.go                   Load() reads env vars, returns *Config with defaults
  validator/
    validator.go                     Validator.Validate() clones + scores, Validator.ListRepos() calls GitHub API
    scorer.go                        Scorer.Score() runs 4 checks, returns ScoreBreakdown
    pruner.go                        Pruner.Prune() archives/deletes via `gh` CLI
  db/db.go                           Store wraps *sql.DB, auto-creates repo_scores table
  api/server.go                      HTTP mux: /health, /scores, /scores/{owner}/{repo}
deploy/
  cronjob.yaml                       Two CronJobs: daily validator (04:00 UTC) + weekly pruner (Sunday 05:00 UTC)
  deployment.yaml                    API server Deployment with readiness/liveness probes
  service.yaml                       NodePort Service on 30084
```

## Scoring Logic Deep Dive

All scoring happens in `internal/validator/scorer.go`. The `ScoreBreakdown` struct has four `Detail` fields, each with `Score`, `Max`, and `Notes`.

**Compilation (30 pts)** -- `scoreCompilation()`
- Checks for Makefile first, runs `make build`
- Falls back to language detection: `go.mod` -> `go build ./...`, `Cargo.toml` -> `cargo check`, `package.json` -> `npm install --ignore-scripts`
- No build system = 5 pts (not zero, since the repo may be docs or config)

**Tests (30 pts)** -- `scoreTests()`
- First checks for test file existence by suffix/prefix patterns
- No test files = 0. Test files exist = 10
- Then tries running: `make test` or `go test ./...`
- Tests pass = 30

**README (20 pts)** -- `scoreReadme()`
- Checks README.md, README, readme.md, README.rst
- Absent = 0, under 5 non-empty lines = 5, 5+ lines = 10
- +5 for "install" or "getting started" keywords, +5 for "usage" or "example"

**Code Quality (20 pts)** -- `scoreCodeQuality()`
- Counts non-blank non-comment lines across recognized source extensions
- Under 100 LOC = 0. 100+ LOC = 10
- +5 for zero TODO/FIXME/PLACEHOLDER, -5 for >10 of them
- +3 for .gitignore, +2 for LICENSE file. Capped at 20.

The total is computed in `validator.go` as a simple sum of the four category scores.

## Key Design Decisions

- **Deterministic scoring**: Everything is filesystem-based after the clone. No LLM calls, no external analysis APIs.
- **Shallow clone**: `--depth=1` to minimize bandwidth. Token injected into URL for auth.
- **Temp dir cleanup**: Each validation clones to `CLONE_DIR/repo-validator-{name}` and `os.RemoveAll`s after.
- **Pruner uses `gh` CLI**: Not the GitHub API directly. This respects user auth context and provides safety through `--yes` flags.
- **Auto-migration**: `db.New()` runs `CREATE TABLE IF NOT EXISTS` on connect. No migration tool needed.
- **Go 1.22 routing**: The API server uses the new `"GET /path"` pattern syntax in `http.ServeMux`.

## Environment Variables

| Variable | Default | Used By |
|---|---|---|
| `GITHUB_TOKEN` | *(empty)* | `validate` (private repos), `validate-all`, `prune` |
| `GITHUB_OWNER` | `timholm` | `validate-all` (which user's repos to list) |
| `POSTGRES_URL` | *(empty)* | `validate` (optional save), `scores`, `prune`, `serve` |
| `MIN_SCORE` | `50` | `validate` (exit code), `validate-all`, `prune` (threshold) |
| `CLONE_DIR` | `os.TempDir()` | `validate`, `validate-all` (where to clone) |

## Conventions

- Go standard layout with `internal/` packages
- No interfaces unless needed for testing -- concrete types throughout
- Error handling: wrap with `fmt.Errorf("context: %w", err)`, never swallow errors silently
- CLI errors print to stderr, scoring output prints to stdout
- All times are UTC
- Database operations are context-aware
- Cobra for CLI, no other frameworks

## Common Tasks

**Add a new language**: Update three places in `scorer.go`:
1. `srcExts` map in `countSourceLines()` -- add the file extension
2. `scoreTests()` -- add the test file suffix/prefix pattern
3. `scoreCompilation()` -- add the build command with project file detection

**Add a new scoring category**: Update `ScoreBreakdown` in `scorer.go`, add a scoring method, call it from `Score()`, update the total sum in `validator.go`. Categories must sum to 100.

**Add a new CLI command**: Add a `&cobra.Command{}` in `main.go`, register it with `root.AddCommand()`.

**Add a new API endpoint**: Add `mux.HandleFunc()` in `NewServer()` in `server.go`, implement the handler method on `*Server`.
