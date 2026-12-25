package cli

import (
	"strings"
	"testing"
)

func TestGoalShowsInStatusAndState(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	if code, _, errs := h.run("launch", "implementer", "--goal", " ship v1 ", "--paths", "a", "--text", "x"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	for _, cmd := range []string{"status", "state"} {
		if _, out, _ := h.run(cmd, "--json"); !strings.Contains(out, "ship v1") {
			t.Errorf("%s: %s", cmd, out)
		}
	}
}
