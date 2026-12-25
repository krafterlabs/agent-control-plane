package cli

import (
	"strings"
	"testing"
)

func TestPauseAndResumeATicketAndTheQueue(t *testing.T) {
	h := newHarness(t)
	runningTicket(t, h, "parser")
	code, _, errs := h.run("launch", "implementer", "--name", "waiting", "--paths", "parser.go", "--text", "next")
	if code != ExitQueued {
		t.Fatalf("launch: %d %q", code, errs)
	}
	if code, out, errs := h.run("pause", "waiting"); code != ExitOK || !strings.Contains(out, "paused waiting") {
		t.Fatalf("pause: %d %q %q", code, out, errs)
	}
	if code, out, _ := h.run("state", "--json"); code != ExitOK || !strings.Contains(out, `"held by owner"`) {
		t.Fatalf("a paused ticket does not say why it waits: %d %s", code, out)
	}
	if code, out, errs := h.run("resume", "waiting"); code != ExitOK || !strings.Contains(out, "resumed waiting") {
		t.Fatalf("resume: %d %q %q", code, out, errs)
	}
	if code, _, _ := h.run("pause", "parser"); code != ExitError {
		t.Fatalf("a running ticket was paused: %d", code)
	}
	if code, _, _ := h.run("pause", "--queue"); code != ExitError {
		t.Fatalf("an orchestrator paused everyone's queue: %d", code)
	}
	underDashboard(t, h)
	if code, _, errs := h.run("pause", "--operator", "--queue"); code != ExitOK {
		t.Fatalf("pause queue: %d %q", code, errs)
	}
	if code, out, _ := h.run("state", "--json"); code != ExitOK || !strings.Contains(out, `"queue_paused": true`) {
		t.Fatalf("state: %d %s", code, out)
	}
	if code, _, errs := h.run("pause", "--operator", "waiting"); code != ExitOK {
		t.Fatalf("operator pause: %d %q", code, errs)
	}
	if code, out, _ := h.run("state", "--json"); code != ExitOK || !strings.Contains(out, `"held": true`) {
		t.Fatalf("state: %d %s", code, out)
	}
}

func TestPauseUsage(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"pause"}, {"resume"}, {"pause", "--queue", "T1"}} {
		if code, _, _ := h.run(args...); code != ExitUsage {
			t.Errorf("%v: %d", args, code)
		}
	}
}
