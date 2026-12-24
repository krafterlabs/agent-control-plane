package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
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

func TestTicketRowWithoutDependenciesSendsAnEmptyList(t *testing.T) {
	b, err := json.Marshal(ticketRow(task.Ticket{State: task.Dropped}))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if string(got["deps"]) != "[]" {
		t.Fatalf("deps = %s, want []: the page drops a ticket whose deps is not a list", got["deps"])
	}
}

func TestTicketRowTimesFollowTheCurrentAttempt(t *testing.T) {
	cases := []struct {
		name      string
		tk        task.Ticket
		wantStart bool
		wantEnd   bool
	}{
		{"running", task.Ticket{State: task.Running, ReservedAt: 1000}, true, false},
		{"closed", task.Ticket{State: task.Closed, ReservedAt: 1000, ClosedAt: 2000}, true, true},
		{"failed", task.Ticket{State: task.Failed, ReservedAt: 1000, ClosedAt: 2000}, true, true},
		{"reworked and queued again", task.Ticket{State: task.Queued, ReservedAt: 1000, ClosedAt: 2000}, false, false},
		{"stale", task.Ticket{State: task.Stale, ReservedAt: 1000, ClosedAt: 2000}, true, false},
		{"never started", task.Ticket{State: task.Queued}, false, false},
	}
	for _, c := range cases {
		row := ticketRow(c.tk)
		if _, ok := row["started_at"]; ok != c.wantStart {
			t.Errorf("%s: started_at present %v, want %v", c.name, ok, c.wantStart)
		}
		if _, ok := row["ended_at"]; ok != c.wantEnd {
			t.Errorf("%s: ended_at present %v, want %v", c.name, ok, c.wantEnd)
		}
	}
}

func TestLaunchRecordsAnAbsoluteWorkingDirectory(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatal(errs)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range []struct{ flag, want string }{{"", here}, {"sub", filepath.Join(here, "sub")}, {"/repo", "/repo"}} {
		args := []string{"launch", "implementer", "--text", "x", "--read-only", "--name", fmt.Sprintf("n%d", i), "--json"}
		if c.flag != "" {
			args = append(args, "--cwd", c.flag)
		}
		code, out, errs := h.run(args...)
		var rec struct{ Ticket string }
		if (code != ExitOK && code != ExitQueued) || json.Unmarshal([]byte(out), &rec) != nil {
			t.Fatalf("code %d out %q err %q", code, out, errs)
		}
		a, err := app.Open(context.Background(), func(k string) string { return h.env[k] }, app.Options{})
		if err != nil {
			t.Fatal(err)
		}
		tk, err := getTicket(context.Background(), a, rec.Ticket)
		a.Close()
		if err != nil || tk.Brief.CWD != c.want {
			t.Fatalf("cwd %q: recorded %q (%v)", c.flag, tk.Brief.CWD, err)
		}
	}
}

func TestOperatorCloseFreesATicketWithoutTheOwner(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	h.proc = procMap{parent: map[int]int{300: 1}, birth: map[int]string{}, cmd: map[int][]string{}}
	if code, _, errs := h.run("close", id, "--dropped", "--reason", "x", "--operator"); code != ExitError || !strings.Contains(errs, "interactive terminal") {
		t.Fatalf("without a terminal: %d %q", code, errs)
	}
	old := operatorTerminal
	operatorTerminal = func(io.Reader) bool { return true }
	t.Cleanup(func() { operatorTerminal = old })
	if code, _, _ := h.run("close", id, "--operator"); code != ExitUsage {
		t.Fatalf("accepting as operator: %d", code)
	}
	h.env["ACP_TICKET"] = id
	if code, _, errs := h.run("close", id, "--dropped", "--reason", "x", "--operator"); code != ExitError || !strings.Contains(errs, "managed worker") {
		t.Fatalf("from a worker: %d %q", code, errs)
	}
	delete(h.env, "ACP_TICKET")
	if code, out, errs := h.run("close", id, "--dropped", "--reason", "x", "--operator"); code != ExitOK || out != "closed parser as dropped\n" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestStatusRefusesMoreThanOneTicket(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("status", "a", "b")
	if code != ExitUsage || !strings.Contains(errs, "usage: acp status") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestLaunchOnANamedProvider(t *testing.T) {
	h := newHarness(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(h.home, "config.yml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.run("role", "orchestrator")
	paths, err := app.ResolvePaths(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(context.Background(), paths.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutQuota("codex", constants.QUOTA_POOL_SEVEN_DAY, 55, now, now.Add(time.Hour))
	}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	_, out, errs := h.run("launch", "--preview", "implementer", "--text", "a", "--provider", "codex")
	if strings.Contains(out, "balanced") || !strings.Contains(out, "codex weekly quota 55%") {
		t.Fatalf("preview: %q %q", out, errs)
	}
	_, _, errs = h.run("launch", "implementer", "--text", "a", "--provider", "codex")
	if !strings.Contains(errs, "warning: codex weekly quota 55%") {
		t.Fatalf("launch: %q", errs)
	}
	if code, _, errs := h.run("launch", "implementer", "--text", "a", "--provider", "nope"); code == ExitOK || !strings.Contains(errs, "unknown provider") {
		t.Fatalf("unknown provider: %d %q", code, errs)
	}
}
