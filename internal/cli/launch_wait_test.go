package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"acp/internal/app"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/terminal/fake"
	"acp/internal/types"
)

func fastWait(t *testing.T) {
	old := launchWaitPoll
	launchWaitPoll = 5 * time.Millisecond
	t.Cleanup(func() { launchWaitPoll = old })
}

func ledger(t *testing.T, h *harness) *store.Store {
	t.Helper()
	p, _ := app.ResolvePaths(func(k string) string { return h.env[k] })
	for i := 0; i < 200; i++ {
		if _, err := os.Stat(p.DBPath()); err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	st, err := store.Open(context.Background(), p.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func whenRunning(t *testing.T, st *store.Store, fn func(tx *store.Tx, tk task.Ticket) error) {
	t.Helper()
	for i := 0; i < 400; i++ {
		var ts []task.Ticket
		st.View(context.Background(), func(tx *store.Tx) (err error) { ts, err = tx.List(task.Running); return })
		if len(ts) == 1 {
			if err := st.Tx(context.Background(), func(tx *store.Tx) error { return fn(tx, ts[0]) }); err != nil {
				t.Error(err)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("the ticket never ran")
}

type waitResult struct {
	code      int
	out, errs string
}

func launchWaiting(h *harness, args ...string) chan waitResult {
	done := make(chan waitResult, 1)
	go func() {
		code, out, errs := h.run(append([]string{"launch"}, args...)...)
		done <- waitResult{code, out, errs}
	}()
	return done
}

func TestLaunchWaitPrintsTheReport(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	done := launchWaiting(h, "--wait", "--timeout", "10s", "implementer", "--paths", "a", "--text", "do it")
	whenRunning(t, ledger(t, h), func(tx *store.Tx, tk task.Ticket) error {
		if err := tx.Move(tk.ID, task.Running, task.Reported, ""); err != nil {
			return err
		}
		return tx.Event(tk.ID, "report", "tests pass\x1b[2J")
	})
	r := <-done
	if r.code != ExitOK || !strings.Contains(r.out, "reported") || !strings.Contains(r.out, "tests pass") || strings.Contains(r.out, "\x1b") {
		t.Fatalf("%d out %q err %q", r.code, r.out, r.errs)
	}
}

func TestLaunchWaitJSON(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	done := launchWaiting(h, "--wait", "--json", "implementer", "--paths", "a", "--text", "do it")
	whenRunning(t, ledger(t, h), func(tx *store.Tx, tk task.Ticket) error {
		if err := tx.Move(tk.ID, task.Running, task.Reported, ""); err != nil {
			return err
		}
		return tx.Event(tk.ID, "report", "done")
	})
	r := <-done
	var got struct {
		Ticket, State, Evidence string
		TimedOut                bool `json:"timed_out"`
	}
	if r.code != ExitOK || json.Unmarshal([]byte(r.out), &got) != nil || got.State != "reported" || got.Evidence != "done" || got.TimedOut {
		t.Fatalf("%d %q %q", r.code, r.out, r.errs)
	}
}

func TestLaunchWaitFailsWhenTheTicketEndsBadly(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	done := launchWaiting(h, "--wait", "implementer", "--paths", "a", "--text", "do it")
	whenRunning(t, ledger(t, h), func(tx *store.Tx, tk task.Ticket) error {
		return tx.Move(tk.ID, task.Running, task.Blocked, "terminal lost")
	})
	r := <-done
	if r.code != ExitError || !strings.Contains(r.out+r.errs, "blocked") || !strings.Contains(r.out+r.errs, "terminal lost") {
		t.Fatalf("%d %q %q", r.code, r.out, r.errs)
	}
}

func TestLaunchWaitTimesOut(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	code, out, errs := h.run("launch", "--wait", "--timeout", "50ms", "implementer", "--paths", "a", "--text", "x")
	if code != ExitError || !strings.Contains(errs, "timed out") || !strings.Contains(out, "running") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestLaunchWaitOnAQueuedTicketExitsQueued(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	_, first, _ := h.run("launch", "--json", "implementer", "--paths", "a", "--text", "first")
	var rec struct{ Ticket string }
	json.Unmarshal([]byte(first), &rec)
	code, out, errs := h.run("launch", "--wait", "--timeout", "50ms", "--after", rec.Ticket, "implementer", "--paths", "b", "--text", "second")
	if code != ExitQueued || !strings.Contains(errs, "timed out") || !strings.Contains(out, "queued") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestLaunchWaitFlagErrors(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{
		{"launch", "--wait", "--preview", "implementer", "--text", "x"},
		{"launch", "--timeout", "1m", "implementer", "--text", "x"},
		{"launch", "--wait", "--timeout", "0s", "implementer", "--text", "x"},
	} {
		if code, _, errs := h.run(args...); code != ExitUsage {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
}

func TestLaunchWaitHidesAnOldReportWhenTheTicketEndsBadly(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	done := launchWaiting(h, "--wait", "implementer", "--paths", "a", "--text", "do it")
	whenRunning(t, ledger(t, h), func(tx *store.Tx, tk task.Ticket) error {
		if err := tx.Event(tk.ID, "report", "evidence from an earlier attempt"); err != nil {
			return err
		}
		return tx.Move(tk.ID, task.Running, task.Blocked, "terminal lost")
	})
	r := <-done
	if r.code != ExitError || strings.Contains(r.out, "earlier attempt") {
		t.Fatalf("%d %q %q", r.code, r.out, r.errs)
	}
}

func TestBlockedOnInput(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	hook := func(state string, d time.Duration) types.Activity {
		return types.Activity{State: state, Source: "hook", Since: start.Add(d)}
	}
	guess := types.Activity{State: "waiting_input", Source: "pane", Heuristic: true}
	for _, tc := range []struct {
		name   string
		act    types.Activity
		streak int
		want   bool
	}{
		{"hook prompt after the wait began", hook("waiting_input", time.Second), 1, true},
		{"hook prompt left over from before", hook("waiting_input", -time.Minute), 9, false},
		{"hook says working", hook("working", time.Second), 9, false},
		{"screen guess seen once", guess, 1, false},
		{"screen guess that stays", guess, 3, true},
		{"nothing known", types.Activity{State: "unknown"}, 9, false},
	} {
		if got := blockedOnInput(tc.act, start, tc.streak); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}

func TestLaunchWaitReturnsWhenTheWorkerAsksSomething(t *testing.T) {
	fastWait(t)
	h := newHarness(t)
	h.run("role", "orchestrator")
	done := launchWaiting(h, "--wait", "--timeout", "30s", "implementer", "--paths", "a", "--text", "do it")
	st := ledger(t, h)
	whenRunning(t, st, func(tx *store.Tx, tk task.Ticket) error {
		return tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: "waiting_input", TS: time.Now().Add(time.Second)})
	})
	select {
	case r := <-done:
		if r.code != ExitError || !strings.Contains(r.errs, "is waiting for input") || !strings.Contains(r.errs, "--receipt") || strings.Contains(r.errs, "timed out") {
			t.Fatalf("%d %q %q", r.code, r.out, r.errs)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("--wait kept waiting on a worker that is asking for input")
	}
}

func TestStatusOfATicketShowsThatItIsWaiting(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	h.run("launch", "implementer", "--paths", "a", "--text", "do it")
	var id string
	whenRunning(t, ledger(t, h), func(tx *store.Tx, tk task.Ticket) error {
		id = tk.ID
		return tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: "waiting_input", TS: time.Now()})
	})
	_, out, errs := h.run("status", id)
	if !strings.Contains(out, "activity: waiting_input") {
		t.Fatalf("out %q err %q", out, errs)
	}
}

func TestOnlyANonWorkerSeesAWaitingWorkersScreen(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	host := fake.New()
	h, err := host.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := host.Send(ctx, h, "Do you want to run deploy.sh?"); err != nil {
		t.Fatal(err)
	}
	tk := task.Ticket{ID: "T1", State: task.Running, Attempt: "att1"}
	err = st.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.PutSession(store.Session{ID: task.SessionID("T1"), Role: "driver", Locator: h.Locator, Birth: h.Birth, Attempt: "att1"}); err != nil {
			return err
		}
		return tx.PutActivity(store.ActivityRow{Ticket: "T1", Attempt: "att1", State: "waiting_input", TS: time.Now()})
	})
	if err != nil {
		t.Fatal(err)
	}
	a := &app.App{Store: st, Host: host, Sess: &session.Manager{Store: st, Host: host}}
	for _, tc := range []struct {
		caller string
		sees   bool
	}{{"", true}, {"T2", false}, {"T1", false}} {
		var out bytes.Buffer
		printActivity(ctx, a, IO{Out: &out, Getenv: func(k string) string {
			if k == "ACP_TICKET" {
				return tc.caller
			}
			return ""
		}}, tk)
		if !strings.Contains(out.String(), "activity: waiting_input") {
			t.Fatalf("caller %q: no activity line in %q", tc.caller, out.String())
		}
		if got := strings.Contains(out.String(), "deploy.sh"); got != tc.sees {
			t.Errorf("caller %q: saw the screen = %v, want %v\n%s", tc.caller, got, tc.sees, out.String())
		}
	}
}
