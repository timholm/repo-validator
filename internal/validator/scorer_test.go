package validator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScoreReadme_NoReadme(t *testing.T) {
	dir := t.TempDir()
	s := &Scorer{dir: dir}
	d := s.scoreReadme()
	if d.Score != 0 {
		t.Errorf("expected score 0 for missing README, got %d", d.Score)
	}
	if d.Max != 20 {
		t.Errorf("expected max 20, got %d", d.Max)
	}
}

func TestScoreReadme_ShortReadme(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Hello\nShort.\n"), 0644)
	s := &Scorer{dir: dir}
	d := s.scoreReadme()
	if d.Score != 5 {
		t.Errorf("expected score 5 for short README, got %d", d.Score)
	}
}

func TestScoreReadme_GoodReadme(t *testing.T) {
	dir := t.TempDir()
	content := "# My Project\n\nA great tool.\n\n## Installation\n\nRun go install.\n\n## Usage\n\nRun my-tool run.\n\nMore details here.\nAnother line.\nYet another.\n"
	os.WriteFile(filepath.Join(dir, "README.md"), []byte(content), 0644)
	s := &Scorer{dir: dir}
	d := s.scoreReadme()
	if d.Score < 15 {
		t.Errorf("expected score >= 15 for good README, got %d", d.Score)
	}
}

func TestScoreCodeQuality_NoCode(t *testing.T) {
	dir := t.TempDir()
	s := &Scorer{dir: dir}
	d := s.scoreCodeQuality()
	if d.Score != 0 {
		t.Errorf("expected score 0 for no code, got %d", d.Score)
	}
}

func TestScoreCodeQuality_WithCode(t *testing.T) {
	dir := t.TempDir()
	var lines strings.Builder
	lines.WriteString("package main\n\n")
	for i := 0; i < 150; i++ {
		lines.WriteString("var x" + itoa(i) + " = " + itoa(i) + "\n")
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(lines.String()), 0644)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*.exe\n"), 0644)
	os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("MIT\n"), 0644)

	s := &Scorer{dir: dir}
	d := s.scoreCodeQuality()
	if d.Score < 15 {
		t.Errorf("expected score >= 15 for code with gitignore and license, got %d", d.Score)
	}
}

func TestScoreCodeQuality_WithTODOs(t *testing.T) {
	dir := t.TempDir()
	var lines strings.Builder
	lines.WriteString("package main\n\n")
	for i := 0; i < 120; i++ {
		lines.WriteString("var x" + itoa(i) + " = " + itoa(i) + " // TODO: fix this\n")
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(lines.String()), 0644)

	s := &Scorer{dir: dir}
	d := s.scoreCodeQuality()
	if d.Score > 10 {
		t.Errorf("expected score <= 10 for code full of TODOs, got %d", d.Score)
	}
}

func TestFindFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main_test.go"), []byte("package main\n"), 0644)

	s := &Scorer{dir: dir}
	if !s.findFiles("_test.go") {
		t.Error("expected to find _test.go files")
	}
	if s.findFiles("_test.rs") {
		t.Error("expected not to find _test.rs files")
	}
}

func TestScoreCompilation_GoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n\ngo 1.22\n"), 0644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)

	s := &Scorer{dir: dir}
	d := s.scoreCompilation(context.Background())
	if d.Score != 30 {
		t.Errorf("expected score 30 for valid Go project, got %d (notes: %s)", d.Score, d.Notes)
	}
}

func TestScoreCompilation_BrokenGoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n\ngo 1.22\n"), 0644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { BROKEN }\n"), 0644)

	s := &Scorer{dir: dir}
	d := s.scoreCompilation(context.Background())
	if d.Score != 0 {
		t.Errorf("expected score 0 for broken Go project, got %d", d.Score)
	}
}

func TestScoreTests_GoTestsPass(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n\ngo 1.22\n"), 0644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n"), 0644)
	testCode := "package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Error(\"1+2 should be 3\")\n\t}\n}\n"
	os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(testCode), 0644)

	s := &Scorer{dir: dir}
	d := s.scoreTests(context.Background())
	if d.Score != 30 {
		t.Errorf("expected score 30 for passing Go tests, got %d (notes: %s)", d.Score, d.Notes)
	}
}

func TestScoreTests_NoTests(t *testing.T) {
	dir := t.TempDir()
	s := &Scorer{dir: dir}
	d := s.scoreTests(context.Background())
	if d.Score != 0 {
		t.Errorf("expected score 0 for no tests, got %d", d.Score)
	}
}

func TestFullScore(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n\ngo 1.22\n"), 0644)

	var code strings.Builder
	code.WriteString("package main\n\nimport \"fmt\"\n\n")
	for i := 0; i < 160; i++ {
		code.WriteString("func f" + itoa(i) + "() int { return " + itoa(i) + " }\n")
	}
	code.WriteString("\nfunc main() { fmt.Println(f0()) }\n")
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(code.String()), 0644)

	testCode := "package main\n\nimport \"testing\"\n\nfunc TestF0(t *testing.T) {\n\tif f0() != 0 {\n\t\tt.Error(\"f0 should return 0\")\n\t}\n}\n"
	os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(testCode), 0644)

	readme := "# Test Project\n\nA test project.\n\n## Installation\n\ngo install\n\n## Usage\n\nRun it.\n\nMore info.\nDetails.\nExtra.\n"
	os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0644)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("bin/\n"), 0644)
	os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("MIT License\n"), 0644)

	s := &Scorer{dir: dir}
	breakdown := s.Score(context.Background())
	total := breakdown.Compilation.Score + breakdown.Tests.Score +
		breakdown.Readme.Score + breakdown.CodeQuality.Score

	if total < 80 {
		t.Errorf("expected total score >= 80 for complete project, got %d", total)
		t.Logf("compilation: %d/%d (%s)", breakdown.Compilation.Score, breakdown.Compilation.Max, breakdown.Compilation.Notes)
		t.Logf("tests: %d/%d (%s)", breakdown.Tests.Score, breakdown.Tests.Max, breakdown.Tests.Notes)
		t.Logf("readme: %d/%d (%s)", breakdown.Readme.Score, breakdown.Readme.Max, breakdown.Readme.Notes)
		t.Logf("code_quality: %d/%d (%s)", breakdown.CodeQuality.Score, breakdown.CodeQuality.Max, breakdown.CodeQuality.Notes)
	}
}

func TestCountSourceLines(t *testing.T) {
	dir := t.TempDir()
	code := "package main\n\n// comment\nfunc main() {}\n\nvar x = 1\n"
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0644)

	s := &Scorer{dir: dir}
	loc := s.countSourceLines()
	if loc != 3 {
		t.Errorf("expected 3 source lines, got %d", loc)
	}
}

func TestTruncate(t *testing.T) {
	if truncate("hello world", 5) != "hello..." {
		t.Errorf("truncate failed: %s", truncate("hello world", 5))
	}
	if truncate("hi", 10) != "hi" {
		t.Errorf("truncate should not modify short strings")
	}
}
