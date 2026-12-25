package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionStartHookEnrollsTheAgentAsOrchestrator(t *testing.T) {
	h := newHarness(t)
	for _, call := range []string{"first start", "after clear"} {
		if code, out := hookRun(h, nil, "claude", "session-start"); code != ExitOK || !strings.Contains(out, "orchestrator") {
			t.Fatalf("%s: %d %q", call, code, out)
		}
	}
	if code, out, errs := h.run("role", "--json"); code != ExitOK || !strings.Contains(out, `"orchestrator"`) {
		t.Fatalf("role: %d %q %q", code, out, errs)
	}
}

func TestSessionStartHookLeavesOtherAgentsAlone(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(*testing.T, *harness)
		env   map[string]string
	}{
		"managed worker": {env: map[string]string{"ACP_TICKET": "T1"}},
		"setting off": {setup: func(t *testing.T, h *harness) {
			if code, out, errs := h.run("config", "set", "default_role", "none"); code != ExitOK {
				t.Fatalf("config set: %d %q %q", code, out, errs)
			}
		}},
		"already a worker": {setup: func(t *testing.T, h *harness) {
			if code, out, errs := h.run("role", "worker"); code != ExitOK {
				t.Fatalf("role worker: %d %q %q", code, out, errs)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			if c.setup != nil {
				c.setup(t, h)
			}
			if code, out := hookRun(h, c.env, "claude", "session-start"); code != ExitOK || out != "" {
				t.Fatalf("%d %q", code, out)
			}
			if _, out, _ := h.run("role", "--json"); strings.Contains(out, `"orchestrator"`) {
				t.Fatalf("enrolled: %q", out)
			}
		})
	}
}

func TestSetupGlobalAsksOnceWhetherNewSessionsOrchestrate(t *testing.T) {
	h := newHarness(t)
	h.env["ACP_INSTALL_HOME"] = t.TempDir()
	old := setupAskTTY
	setupAskTTY = func(IO) bool { return true }
	t.Cleanup(func() { setupAskTTY = old })
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.in = "\nn\n"
	code, out, errs := h.run("setup", "-g", "--binary", bin)
	if code != ExitOK || !strings.Contains(out, "orchestrator") {
		t.Fatalf("setup did not ask: %d %q %q", code, out, errs)
	}
	b, _ := os.ReadFile(filepath.Join(h.home, "config.yml"))
	if !strings.Contains(string(b), "default_role: none") {
		t.Fatalf("the answer was not saved:\n%s", b)
	}
	if _, out, _ := h.run("setup", "-g", "--binary", bin); strings.Contains(out, "orchestrator, so") {
		t.Fatalf("asked again:\n%s", out)
	}
}

func TestCodexWorkerSessionIsRecordedForItsTicketOnly(t *testing.T) {
	h := newHarness(t)
	runningTicket(t, h, "parser")
	var state struct {
		Tickets []struct {
			ID string `json:"id"`
		} `json:"tickets"`
	}
	_, out, _ := h.run("state", "--json")
	if err := json.Unmarshal([]byte(out), &state); err != nil || len(state.Tickets) != 1 {
		t.Fatalf("state: %v %s", err, out)
	}
	rollout := filepath.Join(t.TempDir(), "r.jsonl")
	if err := os.WriteFile(rollout, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	payload := `{"session_id":"01a2ae92-6df9-7ae0-b515-1541923d403d","transcript_path":"` + rollout + `"}`
	saved := func() []string {
		var found []string
		filepath.WalkDir(h.home, func(path string, _ fs.DirEntry, _ error) error {
			if strings.HasSuffix(path, ".codex-session") {
				found = append(found, path)
			}
			return nil
		})
		return found
	}
	for _, c := range []struct {
		provider, ticket string
		want             int
	}{{"codex", "../escape", 0}, {"claude", state.Tickets[0].ID, 0}, {"codex", state.Tickets[0].ID, 1}} {
		h.in = payload
		h.env["ACP_TICKET"] = c.ticket
		if code, _, errs := h.run("hook", c.provider, "session-start"); code != ExitOK {
			t.Fatalf("hook: %d %q", code, errs)
		}
		if got := saved(); len(got) != c.want {
			t.Fatalf("%s %s: saved %v", c.provider, c.ticket, got)
		}
	}
}

func TestCodexSessionWithoutATicketIsNotEnrolled(t *testing.T) {
	h := newHarness(t)
	if code, out := hookRun(h, nil, "codex", "session-start"); code != ExitOK || out != "" {
		t.Fatalf("%d %q", code, out)
	}
	if _, out, _ := h.run("role", "--json"); strings.Contains(out, `"orchestrator"`) {
		t.Fatalf("enrolled: %q", out)
	}
}
