package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"acp/internal/config"
)

func TestUsageCacheRecomputesOnlyAfterRefreshWindow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude", "projects", "p")
	os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "s.jsonl")
	os.WriteFile(file, []byte(`{"usage":{"input_tokens":10}}`+"\n"), 0o600)
	cfg := config.UsageConfig{Enabled: true}
	c := &usageCache{}
	now := time.Now()
	if got := c.get(cfg, now); got[0].Tokens != 10 {
		t.Fatalf("first read %+v", got)
	}
	os.WriteFile(file, []byte(`{"usage":{"input_tokens":99}}`+"\n"), 0o600)
	if got := c.get(cfg, now.Add(2*time.Second)); got[0].Tokens != 10 {
		t.Fatalf("expected cached reading, got %+v", got)
	}
	if got := c.get(cfg, now.Add(2*time.Minute)); got[0].Tokens != 99 {
		t.Fatalf("expected refresh, got %+v", got)
	}
	if got := c.get(config.UsageConfig{}, now); got != nil {
		t.Fatalf("disabled must return nil: %+v", got)
	}
}
