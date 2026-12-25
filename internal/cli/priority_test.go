package cli

import (
	"strings"
	"testing"
)

func TestPriorityChangesOnlyQueuedWork(t *testing.T) {
	h := newHarness(t)
	runningTicket(t, h, "parser")
	if code, _, errs := h.run("launch", "implementer", "--name", "waiting", "--paths", "parser.go", "--text", "next"); code != ExitQueued {
		t.Fatalf("launch: %d %q", code, errs)
	}
	if code, out, errs := h.run("priority", "waiting", "high"); code != ExitOK || !strings.Contains(out, "waiting is now high priority") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if code, _, errs := h.run("priority", "parser", "high"); code != ExitError || !strings.Contains(errs, "only queued") {
		t.Fatalf("%d %q", code, errs)
	}
	for _, args := range [][]string{{"priority", "waiting"}, {"priority", "waiting", "urgent"}} {
		if code, _, _ := h.run(args...); code != ExitUsage {
			t.Errorf("%v: %d", args, code)
		}
	}
}
