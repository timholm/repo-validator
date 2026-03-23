# AGENTS.md

## Agent Instructions for repo-validator

### Purpose
This repo validates other repos shipped by claude-code-factory. It is a quality gate, not a code generator.

### How to modify scoring
Scoring logic lives in `internal/validator/scorer.go`. Each category returns a `Detail` struct with score, max, and notes. The four categories are:
1. **Compilation** (30 pts) - `scoreCompilation()` - Tries make build, then native build for detected language
2. **Tests** (30 pts) - `scoreTests()` - Checks for test files, then runs them
3. **README** (20 pts) - `scoreReadme()` - Checks existence, length, sections
4. **Code Quality** (20 pts) - `scoreCodeQuality()` - LOC count, TODO scan, gitignore, license

### Adding a new language
1. Add file extension to `srcExts` map in `countSourceLines()`
2. Add test file pattern to `scoreTests()` detection
3. Add build command to `scoreCompilation()`

### Adding a new scoring category
1. Add a new `Detail` field to `ScoreBreakdown`
2. Add scoring method to `Scorer`
3. Call it from `Score()` and include in total calculation in `validator.go`
4. Adjust max points (must sum to 100)

### Testing
Run `make test`. Tests use temporary directories with synthetic repo structures.
No Postgres required for unit tests.
