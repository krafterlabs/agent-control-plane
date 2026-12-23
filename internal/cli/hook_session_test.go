package cli

import (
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
