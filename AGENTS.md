# AGENTS.md

Instructions for AI coding agents (Codex, Devin, Claude Code sub-agents, etc.) working on repo-validator.

## What This Repo Does

repo-validator is the automated quality gate for claude-code-factory. It is NOT a code generator. It is a judge. It clones GitHub repos, builds them, runs their tests, scores them 0-100, stores results in Postgres, and prunes repos that score below the threshold.

## Before You Start

```bash
make build    # Must compile cleanly
make test     # Must pass with -race
make lint     # Must pass go vet
```

Run all three before submitting any change. Tests use temp directories and require no external services.

## Architecture Overview

| File | Role | Key Types/Functions |
|---|---|---|
| `main.go` | CLI entry point | 5 cobra subcommands: validate, validate-all, scores, prune, serve |
| `internal/config/config.go` | Configuration | `Config` struct, `Load()` reads env vars |
| `internal/validator/validator.go` | Orchestration | `Validator.Validate()`, `Validator.ListRepos()`, `Result` struct |
| `internal/validator/scorer.go` | Scoring engine | `Scorer.Score()`, `ScoreBreakdown`, `Detail` struct |
| `internal/validator/pruner.go` | Repo cleanup | `Pruner.Prune()` calls `gh` CLI |
| `internal/db/db.go` | Persistence | `Store.SaveScore()`, `Store.ListScores()`, `Store.GetScore()` |
| `internal/api/server.go` | HTTP API | `NewServer()`, handlers for /health, /scores, /scores/{owner}/{repo} |

## Modification Playbooks

### Adding Support for a New Programming Language

Three changes required, all in `internal/validator/scorer.go`:

1. **Source line counting** -- Add the file extension to the `srcExts` map in `countSourceLines()`:
   ```go
   ".kt": true,  // Kotlin
   ```

2. **Test file detection** -- Add the test file naming pattern to `scoreTests()`:
   ```go
   hasTestFiles := s.findFiles("_test.go") || s.findFiles("Test.kt") || ...
   ```

3. **Build command** -- Add a detection block to `scoreCompilation()`:
   ```go
   if _, err := os.Stat(filepath.Join(s.dir, "build.gradle.kts")); err == nil {
       cmd := exec.CommandContext(ctx, "gradle", "compileKotlin")
       // ...
   }
   ```

Order matters in `scoreCompilation()` -- Makefile check comes first and takes priority.

### Adding a New Scoring Category

1. Add a `Detail` field to `ScoreBreakdown` in `scorer.go`
2. Write a scoring method on `*Scorer` that returns `Detail`
3. Call it from `Scorer.Score()` and add the result to the struct
4. Update the total sum in `validator.go` `Validate()` to include the new field
5. Redistribute point maximums -- they must sum to exactly 100
6. Write tests using `setupTestRepo()` helper in `scorer_test.go`

### Adding a New CLI Command

1. Define a `&cobra.Command{}` in `main.go`
2. Add flags with `cmd.Flags().String/Bool/Int()`
3. Register with `root.AddCommand(yourCmd)`
4. Follow the existing pattern: load config at top of `RunE`, get store if needed, close on defer

### Adding a New API Endpoint

1. Add `mux.HandleFunc("METHOD /path", s.handlerName)` in `NewServer()` in `server.go`
2. Implement the handler method on `*Server`
3. Write a test in `server_test.go` using `httptest.NewRequest` + `httptest.NewRecorder`

### Modifying the Database Schema

The table is auto-created in `db.New()` via `CREATE TABLE IF NOT EXISTS`. To add columns:
1. Add the column to the `createTable` const in `db.go`
2. Add an `ALTER TABLE` migration after the CREATE (also idempotent with `IF NOT EXISTS` or equivalent)
3. Update `ScoreRow` struct and all Scan/Insert calls
4. The `details_json JSONB` column is schemaless -- prefer storing new data there when possible

## Testing Patterns

Tests live next to the code they test (`_test.go` in the same package).

- **Scorer tests** (`scorer_test.go`): Use `setupTestRepo(t, map[string]string{...})` to create temp directories with specific file layouts. No mocking needed.
- **Config tests** (`config_test.go`): Set/unset env vars, call `Load()`, assert fields. Clean up with `defer os.Unsetenv()`.
- **API tests** (`server_test.go`): Use `httptest` to test handlers directly. The health endpoint works with nil store; score endpoints need a real or mock store.
- **Validator/Pruner tests**: Currently test struct creation. Integration tests that clone real repos are not in the test suite (they require network).

When adding tests: use table-driven tests for multiple cases. Use `t.Helper()` in shared setup functions. Use `t.TempDir()` for filesystem tests (auto-cleaned).

## Rules

- No external dependencies beyond what is in `go.mod` without justification. This tool must stay lean.
- No interfaces unless required for testing. Use concrete types.
- All errors must be wrapped with context: `fmt.Errorf("doing thing: %w", err)`
- CLI output for humans goes to stdout. Warnings and errors go to stderr.
- All timestamps are UTC.
- The scoring total must always sum to exactly 100 maximum points.
- Pruner operations are destructive. The `--dry-run` flag must always be available and must be the safe default in documentation examples.
- Never commit secrets, tokens, or connection strings. The `.env` file is in `.gitignore`.

## Deployment Context

This runs on a K8s cluster in the `factory` namespace alongside claude-code-factory. The CronJob schedule is coordinated: factory mirrors at 03:00 UTC, validator runs at 04:00 UTC, pruner runs Sundays at 05:00 UTC. The API server is always-on at NodePort 30084. Secrets are managed as K8s secrets, not baked into images.
