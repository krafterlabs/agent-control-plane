package provider

import (
	"context"
	"os/exec"
	"testing"

	"acp/internal/config"
)

func TestHostVersions(t *testing.T) {
	rules, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	run := func(_ context.Context, name string, args ...string) (string, error) {
		switch name {
		case "claude":
			return "2.1.347 (Claude Code)\nmore", nil
		case "codex":
			return "", exec.ErrNotFound
		}
		return "", exec.ErrNotFound
	}
	got := HostVersions(context.Background(), rules, run)
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(got), got)
	}
	if got[0].Name != "claude" || !got[0].Installed || got[0].Version != "2.1.347 (Claude Code)" {
		t.Fatalf("claude mismatch: %+v", got[0])
	}
	if got[1].Name != "codex" || got[1].Installed || got[1].Version != "" {
		t.Fatalf("codex mismatch: %+v", got[1])
	}
	all := HostVersions(context.Background(), nil, run)
	if len(all) != 3 {
		t.Fatalf("nil rules got %d entries, want 3", len(all))
	}
}

func TestVersionSkipsWarningLines(t *testing.T) {
	run := func(_ context.Context, _ string, args ...string) (string, error) {
		return "WARNING: could not create PATH aliases\ncodex-cli 0.180.0\n", nil
	}
	for _, cv := range HostVersions(context.Background(), nil, run) {
		if cv.Version != "codex-cli 0.180.0" {
			t.Fatalf("%s version = %q", cv.Name, cv.Version)
		}
	}
	if res, _ := Canary(context.Background(), "codex", run); res.Version != "codex-cli 0.180.0" {
		t.Fatalf("canary version = %q", res.Version)
	}
}
