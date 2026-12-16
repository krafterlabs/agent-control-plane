package cli

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/task"
)

func seedWorker(t *testing.T, h *harness, id, attempt, birth string) *store.Store {
	t.Helper()
	p, err := app.ResolvePaths(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(p.State, 0o700)
	st, err := store.Open(context.Background(), p.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	err = st.Tx(context.Background(), func(tx *store.Tx) error {
		tk := task.Ticket{ID: id, Receipt: "r-" + id, Brief: task.Brief{Role: "implementer", Text: "x", Scope: task.Scope{Paths: []string{"a"}}}}
		if _, _, err := tx.Submit(tk); err != nil {
			return err
		}
		if err := tx.Reserve(id, attempt, "custom", "gen", time.Now()); err != nil {
			return err
		}
		if err := tx.Move(id, task.Reserved, task.Running, ""); err != nil {
			return err
		}
		return tx.PutSession(store.Session{ID: "run-" + id, Role: "implementer", Locator: "%1", Birth: birth, Attempt: attempt})
	})
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func hookRun(h *harness, env map[string]string, args ...string) (int, string) {
	var out, errb strings.Builder
	io := IO{Out: &out, Err: &errb, In: strings.NewReader(`{"session_id":"s","hook_event_name":"Stop"}`), Pid: h.pid, Proc: h.proc,
		Getenv: func(k string) string {
			if v, ok := env[k]; ok {
				return v
			}
			return h.env[k]
		}}
	return Run(append([]string{"hook"}, args...), io), out.String() + errb.String()
}

func activities(t *testing.T, st *store.Store) map[string]store.ActivityRow {
	t.Helper()
	var got map[string]store.ActivityRow
	if err := st.View(context.Background(), func(tx *store.Tx) (err error) { got, err = tx.Activities(); return }); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestTurnHooksRecordActivityForTheManagedWorker(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	env := map[string]string{"ACP_TICKET": "T1"}
	for _, c := range []struct{ event, want string }{
		{"turn-start", "working"}, {"needs-input", "waiting_input"}, {"turn-end", "idle"},
	} {
		if code, out := hookRun(h, env, "claude", c.event); code != ExitOK || out != "" {
			t.Fatalf("%s: %d %q", c.event, code, out)
		}
		if r := activities(t, st)["T1"]; r.State != c.want || r.Attempt != "a1" || r.Event != c.event {
			t.Fatalf("after %s: %+v", c.event, r)
		}
	}
}

func TestTurnHooksIgnoreEverythingButTheWorkerItself(t *testing.T) {
	h := newHarness(t)
	if code, out := hookRun(h, map[string]string{"ACP_TICKET": "T1"}, "claude", "turn-end"); code != ExitOK || out != "" {
		t.Fatalf("no ledger: %d %q", code, out)
	}
	if _, err := os.Stat(h.home + "/state"); !os.IsNotExist(err) {
		t.Fatal("a turn hook created the ledger")
	}
	st := seedWorker(t, h, "T1", "a1", "999:1")
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"a human session without ACP_TICKET", map[string]string{"ACP_TICKET": ""}},
		{"a process that is not the worker's pane", map[string]string{"ACP_TICKET": "T1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if code, out := hookRun(h, tc.env, "claude", "turn-end"); code != ExitOK || out != "" {
				t.Fatalf("%d %q", code, out)
			}
			if got := activities(t, st); len(got) != 0 {
				t.Fatalf("recorded %+v", got)
			}
		})
	}
}

func TestTurnHooksIgnoreAClaimedTicketThatIsNotTheCallers(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	seedOther := func() error {
		return st.Tx(context.Background(), func(tx *store.Tx) error {
			_, _, err := tx.Submit(task.Ticket{ID: "T2", Receipt: "r-T2", Brief: task.Brief{Role: "implementer", Text: "x"}})
			return err
		})
	}
	if err := seedOther(); err != nil {
		t.Fatal(err)
	}
	hookRun(h, map[string]string{"ACP_TICKET": "T2"}, "claude", "turn-end")
	got := activities(t, st)
	if _, ok := got["T2"]; ok {
		t.Fatalf("the environment chose the ticket: %+v", got)
	}
	if got["T1"].State != "idle" {
		t.Fatalf("the caller's own ticket was not recorded: %+v", got)
	}
}

func TestTurnHooksIgnoreAStaleAttempt(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutSession(store.Session{ID: "run-T1", Role: "implementer", Locator: "%1", Birth: "200:5000", Attempt: "old"})
	})
	hookRun(h, map[string]string{"ACP_TICKET": "T1"}, "claude", "turn-end")
	if got := activities(t, st); len(got) != 0 {
		t.Fatalf("an old attempt's hook was recorded: %+v", got)
	}
}

func TestALateHookWithAnEarlierStampDoesNotWin(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	s := store.Session{ID: "run-T1", Attempt: "a1"}
	t0 := time.Now()
	if err := recordActivity(context.Background(), st, s, "turn-end", t0.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := recordActivity(context.Background(), st, s, "turn-start", t0); err != nil {
		t.Fatal(err)
	}
	if r := activities(t, st)["T1"]; r.State != "idle" {
		t.Fatalf("the hook that fired first but committed last won: %+v", r)
	}
}
