package cli

import (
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
