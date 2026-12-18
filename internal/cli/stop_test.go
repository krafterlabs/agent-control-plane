package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"acp/internal/store"
	"acp/internal/task"
)

func TestStopStalesDependentAfterPrerequisite(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	launchStopTarget(t, h, "live", "live.go")
	if code, out, errs := h.run("launch", "implementer", "--name", "later", "--after", "live", "--paths", "later.go", "--text", "wait"); code != ExitOK && code != ExitQueued {
		t.Fatalf("launch later: %d %q %q", code, out, errs)
	}
	if ticketByName(t, h, "later").State != task.Queued {
		t.Fatalf("later before stop: %s", ticketByName(t, h, "later").State)
	}
	code, out, errs := h.run("stop", "--reason", "halt", "live")
	if code != ExitOK || out != "stopped live\n" || errs != "" {
		t.Fatalf("stop live %d %q %q", code, out, errs)
	}
	if got := ticketByName(t, h, "later"); got.State != task.Stale {
		t.Fatalf("later after stop live: %+v", got)
	}
}

func TestStopOneRunningTicket(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	if code, _, errs := h.run("launch", "implementer", "--name", "parser", "--paths", "a.go", "--text", "do it"); code != ExitOK {
		t.Fatalf("launch %d %q", code, errs)
	}
	tk := onlyRunningTicket(t, h)
	code, out, errs := h.run("stop", "--reason", "superseded", tk.Brief.Name)
	if code != ExitOK || out != "stopped "+tk.Brief.Name+"\n" || errs != "" {
		t.Fatalf("stop %d %q %q", code, out, errs)
	}
	if got := ticketByName(t, h, "parser"); got.State != task.Dropped || got.ID != tk.ID || got.Reason != "superseded" {
		t.Fatalf("after stop %+v", got)
	}
}

func TestStopAllStopsOnlyOwnLiveTickets(t *testing.T) {
	h := newHarness(t)
	writeConfig(t, h.home, strings.Replace(testRules, "max_sessions: 2", "max_sessions: 4", 1))
	h.run("role", "orchestrator")
	launchStopTarget(t, h, "done", "done.go")
	doneID := ticketByName(t, h, "done").ID
	if err := ledger(t, h).Tx(context.Background(), func(tx *store.Tx) error {
		tk, err := tx.Get(doneID)
		if err != nil {
			return err
		}
		return tx.Move(tk.ID, tk.State, task.Reported, "")
	}); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("close", "done"); code != ExitOK || !strings.Contains(out, "closed done") {
		t.Fatalf("close %d %q %q", code, out, errs)
	}
	launchStopTarget(t, h, "live", "live.go")
	launchStopTarget(t, h, "ready", "ready.go")
	readyID := ticketByName(t, h, "ready").ID
	if err := ledger(t, h).Tx(context.Background(), func(tx *store.Tx) error {
		tk, err := tx.Get(readyID)
		if err != nil {
			return err
		}
		return tx.Move(tk.ID, tk.State, task.Reported, "")
	}); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("launch", "implementer", "--name", "later", "--after", "live", "--paths", "later.go", "--text", "wait"); code != ExitOK && code != ExitQueued {
		t.Fatalf("launch later: %d %q %q", code, out, errs)
	}
	own := ticketByName(t, h, "live").Owner
	asOtherOrchestrator(h)
	launchStopTarget(t, h, "theirs", "theirs.go")
	h.pid = 300

	before := listTickets(t, h)
	code, out, errs := h.run("stop", "--all", "--reason", "halt")
	if code != ExitOK || errs != "" {
		t.Fatalf("stop --all %d %q %q", code, out, errs)
	}
	after := listTickets(t, h)
	stopped := 0
	for _, tk := range before {
		now := findTicket(after, tk.ID)
		live := tk.Owner == own && stoppableState(tk.State)
		if live {
			stopped++
			if now.State != task.Dropped || !strings.Contains(out, "stopped "+tk.Brief.Name+"\n") {
				t.Fatalf("own live %s (%s) -> %s\nout %q", tk.Brief.Name, tk.State, now.State, out)
			}
			continue
		}
		if now.State != tk.State || strings.Contains(out, "stopped "+tk.Brief.Name) {
			t.Fatalf("untouched %s changed %s -> %s\nout %q", tk.Brief.Name, tk.State, now.State, out)
		}
	}
	if stopped < 2 {
		t.Fatalf("expected own running and reported tickets to stop, stopped %d\nbefore %+v", stopped, namesOf(before))
	}
	if code, out, errs := h.run("stop", "--all", "--reason", "again"); code != ExitOK || out != "" || errs != "" {
		t.Fatalf("nothing to stop: %d %q %q", code, out, errs)
	}
	for _, tk := range listTickets(t, h) {
		prev := findTicket(after, tk.ID)
		if tk.State != prev.State {
			t.Fatalf("second stop changed %s %s -> %s", tk.Brief.Name, prev.State, tk.State)
		}
	}
}

func TestStopUsage(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{
		{"stop"},
		{"stop", "--all"},
		{"stop", "parser"},
		{"stop", "--reason", "x"},
		{"stop", "--all", "--reason", "x", "parser"},
	} {
		code, out, errs := h.run(args...)
		if code != ExitUsage || out != "" || !strings.Contains(errs, "acp stop:") {
			t.Fatalf("%v: %d out %q err %q", args, code, out, errs)
		}
	}
	if code, _, _ := h.run("stop", "parser"); code != 2 {
		t.Fatalf("missing --reason exit %d", code)
	}
}

func TestStopJSON(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	launchStopTarget(t, h, "parser", "a.go")
	ownID := ticketByName(t, h, "parser")
	asOtherOrchestrator(h)
	launchStopTarget(t, h, "theirs", "b.go")
	h.pid = 300
	theirs := ticketByName(t, h, "theirs")
	code, out, errs := h.run("stop", "--json", "--reason", "halt", "parser", "theirs")
	if code != ExitOK || errs != "" {
		t.Fatalf("json stop %d %q %q", code, out, errs)
	}
	var body struct {
		Stopped []struct {
			Ticket string `json:"ticket"`
			Name   string `json:"name"`
		} `json:"stopped"`
		Skipped []struct {
			Ticket string `json:"ticket"`
			Reason string `json:"reason"`
		} `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(out), &body); err != nil {
		t.Fatalf("unmarshal %v %q", err, out)
	}
	if len(body.Stopped) != 1 || body.Stopped[0].Ticket != ownID.ID || body.Stopped[0].Name != "parser" {
		t.Fatalf("stopped %+v", body.Stopped)
	}
	if len(body.Skipped) != 1 || body.Skipped[0].Ticket != theirs.ID || body.Skipped[0].Reason == "" {
		t.Fatalf("skipped %+v", body.Skipped)
	}
	if ticketByName(t, h, "parser").State != task.Dropped {
		t.Fatal("parser not dropped")
	}
	if ticketByName(t, h, "theirs").State != theirs.State {
		t.Fatal("theirs was touched")
	}
}

func TestStopNeedsOrchestrator(t *testing.T) {
	h := newHarness(t)
	h.run("role", "driver")
	code, _, errs := h.run("stop", "--all", "--reason", "x")
	if code != ExitError || !strings.Contains(errs, "orchestrator") {
		t.Fatalf("%d %q", code, errs)
	}
}

func launchStopTarget(t *testing.T, h *harness, name, path string) {
	t.Helper()
	code, out, errs := h.run("launch", "implementer", "--name", name, "--paths", path, "--text", "do "+name)
	if code != ExitOK && code != ExitQueued {
		t.Fatalf("launch %s: %d %q %q", name, code, out, errs)
	}
}

func asOtherOrchestrator(h *harness) {
	h.proc.parent[400] = 350
	h.proc.parent[350] = 1
	h.proc.birth[350] = "350:9000"
	h.proc.cmd[350] = []string{"codex"}
	h.pid = 400
	h.run("role", "orchestrator")
}

func listTickets(t *testing.T, h *harness) []task.Ticket {
	t.Helper()
	var ts []task.Ticket
	if err := ledger(t, h).View(context.Background(), func(tx *store.Tx) (err error) {
		ts, err = tx.List()
		return
	}); err != nil {
		t.Fatal(err)
	}
	return ts
}

func onlyRunningTicket(t *testing.T, h *harness) task.Ticket {
	t.Helper()
	var found task.Ticket
	n := 0
	for _, tk := range listTickets(t, h) {
		if tk.State == task.Running {
			found = tk
			n++
		}
	}
	if n != 1 {
		t.Fatalf("running tickets: %d", n)
	}
	return found
}

func ticketByName(t *testing.T, h *harness, name string) task.Ticket {
	t.Helper()
	for _, tk := range listTickets(t, h) {
		if tk.Brief.Name == name {
			return tk
		}
	}
	t.Fatalf("no ticket %s", name)
	return task.Ticket{}
}

func findTicket(ts []task.Ticket, id string) task.Ticket {
	for _, tk := range ts {
		if tk.ID == id {
			return tk
		}
	}
	return task.Ticket{}
}

func namesOf(ts []task.Ticket) []string {
	var names []string
	for _, tk := range ts {
		names = append(names, tk.Brief.Name+":"+string(tk.State))
	}
	return names
}

func stoppableState(s task.State) bool {
	switch s {
	case task.Queued, task.Reserved, task.Running, task.Reported, task.Blocked, task.Uncertain:
		return true
	}
	return false
}
