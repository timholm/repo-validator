package validator

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Detail struct {
	Score int    `json:"score"`
	Max   int    `json:"max"`
	Notes string `json:"notes"`
}

type ScoreBreakdown struct {
	Compilation Detail `json:"compilation"`
	Tests       Detail `json:"tests"`
	Readme      Detail `json:"readme"`
	CodeQuality Detail `json:"code_quality"`
}

type Scorer struct {
	dir string
}

func (s *Scorer) Score(ctx context.Context) ScoreBreakdown {
	return ScoreBreakdown{
		Compilation: s.scoreCompilation(ctx),
		Tests:       s.scoreTests(ctx),
		Readme:      s.scoreReadme(),
		CodeQuality: s.scoreCodeQuality(),
	}
}

// scoreCompilation: 30 points max
// Runs `make build` if Makefile exists, otherwise detects language and runs native build.
func (s *Scorer) scoreCompilation(ctx context.Context) Detail {
	d := Detail{Max: 30}

	if _, err := os.Stat(filepath.Join(s.dir, "Makefile")); err == nil {
		cmd := exec.CommandContext(ctx, "make", "build")
		cmd.Dir = s.dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.Score = 0
			d.Notes = "make build failed: " + truncate(string(out), 200)
			return d
		}
		d.Score = 30
		d.Notes = "make build succeeded"
		return d
	}

	// Detect language and try native build
	if _, err := os.Stat(filepath.Join(s.dir, "go.mod")); err == nil {
		cmd := exec.CommandContext(ctx, "go", "build", "./...")
		cmd.Dir = s.dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.Score = 0
			d.Notes = "go build failed: " + truncate(string(out), 200)
			return d
		}
		d.Score = 30
		d.Notes = "go build succeeded"
		return d
	}

	if _, err := os.Stat(filepath.Join(s.dir, "Cargo.toml")); err == nil {
		cmd := exec.CommandContext(ctx, "cargo", "check")
		cmd.Dir = s.dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.Score = 0
			d.Notes = "cargo check failed: " + truncate(string(out), 200)
			return d
		}
		d.Score = 30
		d.Notes = "cargo check succeeded"
		return d
	}

	if _, err := os.Stat(filepath.Join(s.dir, "package.json")); err == nil {
		cmd := exec.CommandContext(ctx, "npm", "install", "--ignore-scripts")
		cmd.Dir = s.dir
		if _, err := cmd.CombinedOutput(); err != nil {
			d.Score = 0
			d.Notes = "npm install failed"
			return d
		}
		d.Score = 20
		d.Notes = "npm install succeeded (no compiled build step detected)"
		return d
	}

	d.Score = 5
	d.Notes = "no recognized build system found"
	return d
}

// scoreTests: 30 points max
func (s *Scorer) scoreTests(ctx context.Context) Detail {
	d := Detail{Max: 30}

	hasTestFiles := s.findFiles("_test.go") || s.findFiles("_test.rs") ||
		s.findFiles(".test.js") || s.findFiles(".test.ts") ||
		s.findFiles("_test.py") || s.findFiles("test_")

	if !hasTestFiles {
		d.Score = 0
		d.Notes = "no test files found"
		return d
	}

	// Has test files: 10 points
	d.Score = 10
	d.Notes = "test files exist"

	// Try running tests
	if _, err := os.Stat(filepath.Join(s.dir, "Makefile")); err == nil {
		cmd := exec.CommandContext(ctx, "make", "test")
		cmd.Dir = s.dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.Score = 10
			d.Notes = "tests exist but make test failed: " + truncate(string(out), 200)
			return d
		}
		d.Score = 30
		d.Notes = "make test passed"
		return d
	}

	if _, err := os.Stat(filepath.Join(s.dir, "go.mod")); err == nil {
		cmd := exec.CommandContext(ctx, "go", "test", "./...")
		cmd.Dir = s.dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.Score = 10
			d.Notes = "tests exist but go test failed: " + truncate(string(out), 200)
			return d
		}
		d.Score = 30
		d.Notes = "go test passed: " + truncate(string(out), 100)
		return d
	}

	return d
}

// scoreReadme: 20 points max
func (s *Scorer) scoreReadme() Detail {
	d := Detail{Max: 20}

	readmePath := ""
	for _, name := range []string{"README.md", "README", "readme.md", "README.rst"} {
		if _, err := os.Stat(filepath.Join(s.dir, name)); err == nil {
			readmePath = filepath.Join(s.dir, name)
			break
		}
	}

	if readmePath == "" {
		d.Score = 0
		d.Notes = "no README found"
		return d
	}

	content, err := os.ReadFile(readmePath)
	if err != nil {
		d.Score = 0
		d.Notes = "README exists but unreadable"
		return d
	}

	text := string(content)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	nonEmpty := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			nonEmpty++
		}
	}

	if nonEmpty < 5 {
		d.Score = 5
		d.Notes = "README exists but too short (" + itoa(nonEmpty) + " non-empty lines)"
		return d
	}

	score := 10
	notes := []string{"README exists (" + itoa(nonEmpty) + " non-empty lines)"}

	// Check for sections
	hasInstall := strings.Contains(strings.ToLower(text), "install") || strings.Contains(strings.ToLower(text), "getting started")
	hasUsage := strings.Contains(strings.ToLower(text), "usage") || strings.Contains(strings.ToLower(text), "example")

	if hasInstall {
		score += 5
		notes = append(notes, "has install/getting-started section")
	}
	if hasUsage {
		score += 5
		notes = append(notes, "has usage/examples section")
	}

	d.Score = score
	d.Notes = strings.Join(notes, "; ")
	return d
}

// scoreCodeQuality: 20 points max
func (s *Scorer) scoreCodeQuality() Detail {
	d := Detail{Max: 20}

	loc := s.countSourceLines()
	if loc < 100 {
		d.Score = 0
		d.Notes = "fewer than 100 lines of real source code (" + itoa(loc) + " lines)"
		return d
	}

	score := 10
	notes := []string{itoa(loc) + " lines of source code"}

	// Check for placeholder TODOs
	todoCount := s.countTODOs()
	if todoCount > 10 {
		score -= 5
		notes = append(notes, itoa(todoCount)+" placeholder TODOs found")
	} else if todoCount > 0 {
		notes = append(notes, itoa(todoCount)+" TODOs (acceptable)")
	} else {
		score += 5
		notes = append(notes, "no placeholder TODOs")
	}

	// Check for .gitignore
	if _, err := os.Stat(filepath.Join(s.dir, ".gitignore")); err == nil {
		score += 3
		notes = append(notes, "has .gitignore")
	}

	// Check for LICENSE
	for _, name := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING"} {
		if _, err := os.Stat(filepath.Join(s.dir, name)); err == nil {
			score += 2
			notes = append(notes, "has LICENSE")
			break
		}
	}

	if score > 20 {
		score = 20
	}

	d.Score = score
	d.Notes = strings.Join(notes, "; ")
	return d
}

// findFiles checks if any file in the repo tree matches the given suffix.
func (s *Scorer) findFiles(suffix string) bool {
	found := false
	filepath.Walk(s.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || found {
			return filepath.SkipDir
		}
		if info.IsDir() {
			base := info.Name()
			if base == ".git" || base == "vendor" || base == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(info.Name(), suffix) || strings.HasPrefix(info.Name(), suffix) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// countSourceLines counts non-blank, non-comment lines in source files.
func (s *Scorer) countSourceLines() int {
	srcExts := map[string]bool{
		".go": true, ".rs": true, ".py": true, ".js": true, ".ts": true,
		".java": true, ".c": true, ".cpp": true, ".h": true, ".rb": true,
		".sh": true, ".zig": true, ".swift": true,
	}

	count := 0
	filepath.Walk(s.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			base := info.Name()
			if base == ".git" || base == "vendor" || base == "node_modules" || base == "target" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(info.Name())
		if !srcExts[ext] {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(string(content), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") ||
				strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			count++
		}
		return nil
	})
	return count
}

// countTODOs counts TODO/FIXME/HACK/PLACEHOLDER comments.
func (s *Scorer) countTODOs() int {
	count := 0
	filepath.Walk(s.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() {
				base := info.Name()
				if base == ".git" || base == "vendor" || base == "node_modules" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		text := strings.ToUpper(string(content))
		count += strings.Count(text, "TODO")
		count += strings.Count(text, "FIXME")
		count += strings.Count(text, "PLACEHOLDER")
		return nil
	})
	return count
}

func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		return s[:maxLen] + "..."
	}
	return s
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
