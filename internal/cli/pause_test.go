package cli

import (
	"encoding/json"
	"fmt"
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

func TestPauseReportsWhatItChangedWhenOneTicketFails(t *testing.T) {
	h := newHarness(t)
	runningTicket(t, h, "parser")
	for _, name := range []string{"one", "two"} {
		if code, _, errs := h.run("launch", "implementer", "--name", name, "--paths", "parser.go", "--text", "next"); code != ExitQueued {
			t.Fatalf("launch: %d %q", code, errs)
		}
	}
	code, out, errs := h.run("pause", "one", "parser", "nope", "two")
	if code != ExitError || !strings.Contains(out, "paused one") || !strings.Contains(out, "paused two") || !strings.Contains(errs, "parser") || !strings.Contains(errs, "nope") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestStateShowsLaunchOrderPriorityAndAPausedQueue(t *testing.T) {
	h := newHarness(t)
	runningTicket(t, h, "parser")
	for _, name := range []string{"first", "second"} {
		h.run("launch", "implementer", "--name", name, "--paths", "parser.go", "--text", "next")
	}
	h.run("priority", "second", "high")
	_, out, _ := h.run("state", "--json")
	var got struct {
		Tickets []struct {
			Name, Priority string
			Position       int
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, tk := range got.Tickets {
		if tk.Position > 0 {
			seen[tk.Name] = fmt.Sprintf("%d %s", tk.Position, tk.Priority)
		}
	}
	if len(seen) != 2 || seen["second"] != "1 high" || seen["first"] != "2 normal" {
		t.Fatalf("%v", seen)
	}
	underDashboard(t, h)
	h.run("pause", "--operator", "--queue")
	if _, out, _ := h.run("state"); !strings.Contains(out, "queue: paused") {
		t.Fatalf("%q", out)
	}
	for _, cmd := range []string{"pause", "resume", "priority"} {
		if _, out, _ := h.run("__complete", cmd, ""); !strings.Contains(out, "first") {
			t.Errorf("%s offers no ticket names: %q", cmd, out)
		}
	}
}
