package cli

import (
	"strings"
	"testing"
)

func TestHandoverUsageAndOperatorOnly(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"handover"}, {"handover", "--to", "s"}, {"handover", "T1"}} {
		if code, _, _ := h.run(args...); code != ExitUsage {
			t.Errorf("%v: %d", args, code)
		}
	}
	runningTicket(t, h, "parser")
	if code, _, errs := h.run("handover", "--to", "s", "parser"); code != ExitError || !strings.Contains(errs, "terminal") {
		t.Fatalf("an agent handed over tickets: %d %q", code, errs)
	}
	underDashboard(t, h)
	if code, _, errs := h.run("handover", "--to", "nobody", "parser"); code != ExitError || !strings.Contains(errs, "not a live orchestrator") {
		t.Fatalf("%d %q", code, errs)
	}
}
