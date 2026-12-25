package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/store"
)

func TestStatusAndStateShowTheCostOfAClaudeTicket(t *testing.T) {
	h := newHarness(t)
	rules := strings.Replace(testRules, "adapter: generic\n    max_sessions: 2\n    command: [\"sleep\", \"60\"]", "adapter: claude\n    max_sessions: 2", 1)
	if err := os.WriteFile(filepath.Join(h.home, "config.yml"), []byte(rules), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	claude := t.TempDir()
	h.env["CLAUDE_CONFIG_DIR"] = claude
	runningTicket(t, h, "parser")
	if _, out, _ := h.run("status"); !strings.Contains(out, "--") {
		t.Fatalf("no transcript yet: %q", out)
	}
	var id string
	if err := ledger(t, h).View(context.Background(), func(tx *store.Tx) error {
		ts, err := tx.List()
		if err == nil {
			id = ts[0].ID
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	line := `{"sessionId":"` + id + `","requestId":"r","message":{"id":"m","model":"claude-x","usage":{"input_tokens":1000,"output_tokens":500}}}` + "\n"
	path := filepath.Join(claude, "projects", "-w", id+".jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := h.run("status"); !strings.Contains(out, "1.5k tok") {
		t.Fatalf("unpriced: %q", out)
	}
	_, out, _ := h.run("state", "--json")
	for _, want := range []string{`"source": "transcript"`, `"input": 1000`, `"cost": null`} {
		if !strings.Contains(out, want) {
			t.Errorf("state lacks %s", want)
		}
	}
}
