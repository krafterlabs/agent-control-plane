package cli

import (
	"io"
	"strings"
	"testing"
)

func TestLaunchEveryStoresAScheduleInsteadOfATicket(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	for _, bad := range [][]string{
		{"launch", "implementer", "--every", "1h", "--text", "x"},
		{"launch", "implementer", "--every", "1h", "--name", "Nightly audit", "--text", "x"},
		{"launch", "implementer", "--every", "1s", "--name", "n", "--text", "x"},
		{"launch", "implementer", "--every", "1h", "--name", "n", "--text", "x", "--wait"},
		{"schedule", "remove"},
	} {
		if code, _, _ := h.run(bad...); code != ExitUsage {
			t.Errorf("%v: %d", bad, code)
		}
	}
	code, out, errs := h.run("launch", "implementer", "--every", "1h", "--name", "nightly", "--paths", "a", "--text", "audit")
	if code != ExitOK || !strings.Contains(out, "nightly") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if code, out, _ := h.run("schedule", "--json"); code != ExitOK || !strings.Contains(out, `"nightly"`) || !strings.Contains(out, `"every": "1h0m0s"`) {
		t.Fatalf("%d %q", code, out)
	}
	if code, out, _ := h.run("status", "--json"); code != ExitOK || strings.Contains(out, "audit") {
		t.Fatalf("submitted early: %q", out)
	}
	if code, _, errs := h.run("launch", "implementer", "--every", "1h", "--name", "nightly", "--text", "again"); code != ExitError || !strings.Contains(errs, "exists") {
		t.Fatalf("%d %q", code, errs)
	}
	if code, _, errs := h.run("schedule", "remove", "nightly"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	h.env["ACP_TICKET"] = "T1"
	if code, _, _ := h.run("schedule", "remove", "nightly"); code != ExitError {
		t.Errorf("a worker removed a schedule")
	}
}

func TestScheduleUsageNamesOperator(t *testing.T) {
	if _, _, errs := newHarness(t).run("schedule", "bogus"); !strings.Contains(errs, "remove NAME [--operator]") {
		t.Fatalf("%q", errs)
	}
}

func TestScheduleCanBeRemovedFromTheOperatorsTerminal(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	if code, _, errs := h.run("launch", "implementer", "--every", "1h", "--name", "orphan", "--text", "x"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	old := operatorTerminal
	t.Cleanup(func() { operatorTerminal = old })
	operatorTerminal = func(io.Reader) bool { return false }
	if code, _, _ := h.run("schedule", "remove", "orphan", "--operator"); code != ExitError {
		t.Fatalf("removed without a terminal: %d", code)
	}
	operatorTerminal = func(io.Reader) bool { return true }
	if code, _, errs := h.run("schedule", "remove", "orphan", "--operator"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
}
