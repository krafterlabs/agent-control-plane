package cli

import (
	"context"
	"io"
	"strings"
	"testing"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashproc"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
)

func underDashboard(t *testing.T, h *harness) {
	t.Helper()
	path, err := dashStateFilePath(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if err := dashproc.Save(path, types.DashboardState{PID: 1, Birth: "d:1", Actions: true}); err != nil {
		t.Fatal(err)
	}
	h.proc = procMap{parent: map[int]int{300: 1}, birth: map[int]string{1: "d:1"}, cmd: map[int][]string{}}
}

func ticketState(t *testing.T, h *harness, id string) task.State {
	t.Helper()
	a, err := app.Open(context.Background(), func(k string) string { return h.env[k] }, app.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	tk, err := getTicket(context.Background(), a, id)
	if err != nil {
		t.Fatal(err)
	}
	return tk.State
}

func TestDashboardAcceptsAndRequeuesForTheOwner(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	a, err := app.Open(context.Background(), func(k string) string { return h.env[k] }, app.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(id, task.Running, task.Reported, "done")
	}); err != nil {
		t.Fatal(err)
	}
	a.Close()
	underDashboard(t, h)
	if code, _, errs := h.run("close", id, "--operator"); code != ExitOK {
		t.Fatalf("accept: %d %q", code, errs)
	}
	if got := ticketState(t, h, id); got != task.Closed {
		t.Fatalf("state %s", got)
	}
	if code, _, errs := h.run("rework", id, "--operator"); code != ExitOK {
		t.Fatalf("rework: %d %q", code, errs)
	}
	if code, _, errs := h.run("launch", "--operator", "--name", "from-page", "--text", "x", "implementer"); code != ExitOK && code != ExitQueued {
		t.Fatalf("launch: %d %q", code, errs)
	}
}

func TestOperatorActionsNeedTheDashboard(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	old := operatorTerminal
	operatorTerminal = func(io.Reader) bool { return true }
	t.Cleanup(func() { operatorTerminal = old })
	for _, args := range [][]string{
		{"rework", id, "--operator"},
		{"send", "--operator", id, "hi"},
		{"launch", "--operator", "--text", "x", "implementer"},
	} {
		if code, _, errs := h.run(args...); code == ExitOK || !strings.Contains(errs, "acp dashboard --actions") {
			t.Fatalf("%v: %d %q", args, code, errs)
		}
	}
	underDashboard(t, h)
	h.env["ACP_TICKET"] = id
	if code, _, errs := h.run("close", id, "--failed", "--reason", "x", "--operator"); code != ExitError || !strings.Contains(errs, "managed worker") {
		t.Fatalf("worker under a dashboard: %d %q", code, errs)
	}
}

func TestDashboardActionsNeedATerminal(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("dashboard", "--actions"); code != ExitError || !strings.Contains(errs, "interactive terminal") {
		t.Fatalf("%d %q", code, errs)
	}
	if code, _, _ := h.run("dashboard", "--actions", "--open"); code != ExitUsage {
		t.Fatalf("--open would put the code on a command line: %d", code)
	}
	if code, _, _ := h.run("dashboard", "--actions", "--ensure"); code != ExitUsage {
		t.Fatalf("with ensure: %d", code)
	}
}

func TestDashboardMessageMayStartWithADash(t *testing.T) {
	h := newHarness(t)
	underDashboard(t, h)
	code, _, errs := h.run("send", "--operator", "--json", "--", "missing", "--help")
	if code == ExitOK || strings.Contains(errs, "usage:") {
		t.Fatalf("the message was read as a flag: %d %q", code, errs)
	}
}

func TestARefusedMessageIsNotLoggedAsSentFromTheDashboard(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	if code, _, errs := h.run("close", id, "--failed", "--reason", "x"); code != ExitOK {
		t.Fatalf("close: %d %q", code, errs)
	}
	underDashboard(t, h)
	if code, _, _ := h.run("send", "--operator", id, "hello"); code == ExitOK {
		t.Fatal("a failed ticket took a message")
	}
	var logged bool
	if err := ledger(t, h).View(context.Background(), func(tx *store.Tx) error {
		events, err := tx.Events(id)
		for _, e := range events {
			logged = logged || e.Kind == constants.OPERATOR_EVENT_PREFIX+"send"
		}
		return err
	}); err != nil || logged {
		t.Fatalf("logged=%v %v", logged, err)
	}
}
