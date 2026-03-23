package validator

import (
	"testing"

	"github.com/timholm/repo-validator/internal/config"
)

func TestNewPruner(t *testing.T) {
	cfg := &config.Config{
		GitHubToken: "test",
		GitHubOwner: "testowner",
	}
	p := NewPruner(cfg)
	if p == nil {
		t.Fatal("expected non-nil pruner")
	}
	if p.cfg != cfg {
		t.Error("pruner config mismatch")
	}
}
