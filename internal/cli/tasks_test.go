package cli

import (
	"encoding/json"
	"testing"
)

func runningTicket(t *testing.T, h *harness, name string) string {
	t.Helper()
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	code, out, errs := h.run("launch", "--json", "implementer", "--name", name, "--paths", name+".go", "--text", "do "+name)
	if code != ExitOK && code != ExitQueued {
		t.Fatalf("launch: %d %q %q", code, out, errs)
	}
	var rec struct {
		Ticket string `json:"ticket"`
		State  string `json:"state"`
	}
	if err := json.Unmarshal([]byte(out), &rec); err != nil || rec.Ticket == "" {
		t.Fatalf("launch json: %v %q", err, out)
	}
	if rec.State != "running" {
		t.Fatalf("ticket %s is %s", rec.Ticket, rec.State)
	}
	return rec.Ticket
}

func TestReportTextUnchanged(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	code, out, errs := h.run("report", "T1", "--evidence", "done")
	if code != ExitOK || out != "reported implementer\n" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestReportJSON(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	code, out, errs := h.run("report", "--json", "T1", "--evidence", "done")
	var got struct {
		Ticket string `json:"ticket"`
		Action string `json:"action"`
		State  string `json:"state"`
	}
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(out), &got) != nil || got.Ticket != "T1" || got.Action != "report" || got.State != "reported" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestCloseTextUnchanged(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	code, out, errs := h.run("close", id, "--dropped", "--reason", "x")
	if code != ExitOK || out != "closed parser as dropped\n" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestCloseJSON(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	code, out, errs := h.run("close", "--json", id, "--dropped", "--reason", "x")
	var got struct {
		Ticket string `json:"ticket"`
		Action string `json:"action"`
		State  string `json:"state"`
	}
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(out), &got) != nil || got.Ticket != id || got.Action != "close" || got.State != "dropped" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}
