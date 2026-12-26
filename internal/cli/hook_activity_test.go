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
	if err := recordActivity(context.Background(), st, s, "turn-end", "", t0.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := recordActivity(context.Background(), st, s, "turn-start", "", t0); err != nil {
		t.Fatal(err)
	}
	if r := activities(t, st)["T1"]; r.State != "idle" {
		t.Fatalf("the hook that fired first but committed last won: %+v", r)
	}
}

func hookPayload(h *harness, ticket, payload string, args ...string) (int, string) {
	var out strings.Builder
	io := IO{Out: &out, Err: &out, In: strings.NewReader(payload), Pid: h.pid, Proc: h.proc,
		Getenv: func(k string) string {
			if k == "ACP_TICKET" {
				return ticket
			}
			return h.env[k]
		}}
	return Run(append([]string{"hook"}, args...), io), out.String()
}

func agentRows(t *testing.T, st *store.Store) map[string]store.AgentRow {
	t.Helper()
	var got map[string]store.AgentRow
	if err := st.View(context.Background(), func(tx *store.Tx) (err error) { got, err = tx.AgentActivities(); return }); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestHooksRecordASessionThatHasNoTicket(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "999:1")
	payload := `{"cwd":"/home/me/shop","tool_name":"Bash","tool_input":{"command":"secret"}}`
	for _, c := range []struct{ event, state, tool string }{
		{"tool-done", "", ""},
		{"turn-start", "working", ""},
		{"needs-input", "waiting_input", "Bash"},
		{"tool-done", "working", ""},
		{"turn-end", "idle", ""},
		{"tool-done", "idle", ""},
	} {
		if code, out := hookPayload(h, "", payload, "claude", c.event); code != ExitOK || out != "" {
			t.Fatalf("%s: %d %q", c.event, code, out)
		}
		r := agentRows(t, st)["200:5000"]
		if r.State != c.state || r.Tool != c.tool || c.state != "" && (r.Folder != "shop" || r.Provider != "claude") {
			t.Fatalf("after %s: %+v", c.event, r)
		}
	}
	if got := activities(t, st); len(got) != 0 {
		t.Fatalf("a session without a ticket wrote ticket activity: %+v", got)
	}
}

func TestToolDoneClearsAWorkersQuestion(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	hookPayload(h, "T1", `{"tool_name":"Edit"}`, "claude", "needs-input")
	if r := activities(t, st)["T1"]; r.State != "waiting_input" || r.Tool != "Edit" {
		t.Fatalf("asking: %+v", r)
	}
	hookPayload(h, "T1", `{"tool_name":"Edit"}`, "claude", "tool-done")
	if r := activities(t, st)["T1"]; r.State != "working" || r.Tool != "" {
		t.Fatalf("after the tool ran: %+v", r)
	}
}

func TestStatusDetailShowsTheBriefAndLastReport(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	err := st.Tx(context.Background(), func(tx *store.Tx) error {
		if err := tx.Event("T1", "report", "first"); err != nil {
			return err
		}
		if err := tx.Event("T1", "report", "second"); err != nil {
			return err
		}
		return tx.Move("T1", task.Running, task.Reported, "")
	})
	if err != nil {
		t.Fatal(err)
	}
	code, out, _ := h.run("status", "--detail", "--json", "T1")
	if code != ExitOK || !strings.Contains(out, `"brief": "x"`) || !strings.Contains(out, `"report": "second"`) {
		t.Fatalf("%d %s", code, out)
	}
	if _, out, _ = h.run("status", "--json", "T1"); strings.Contains(out, "brief") {
		t.Fatalf("the brief leaked without --detail: %s", out)
	}
	if code, _, _ = h.run("status", "--detail"); code != ExitUsage {
		t.Fatalf("--detail without a ticket: %d", code)
	}
}

func TestInitialWatchEventsCarryTheRealMove(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	code, out, _ := h.run("watch", "--json", "--timeout", "1ms", "--interval", "1ms")
	if !strings.Contains(out, `"from":"reserved"`) || !strings.Contains(out, `"to":"running"`) {
		t.Fatalf("%d %s", code, out)
	}
}

func TestOnlyTheAskedToolClearsTheQuestion(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	for _, ticket := range []string{"", "T1"} {
		hookPayload(h, ticket, `{"tool_name":"Bash"}`, "claude", "needs-input")
		hookPayload(h, ticket, `{"tool_name":"Read"}`, "claude", "tool-done")
		state := agentRows(t, st)["200:5000"].State
		if ticket != "" {
			state = activities(t, st)["T1"].State
		}
		if state != "waiting_input" {
			t.Fatalf("ticket %q: another tool cleared the question: %s", ticket, state)
		}
	}
}

func TestDetailHidesAnOlderAttemptsReport(t *testing.T) {
	h := newHarness(t)
	st := seedWorker(t, h, "T1", "a1", "200:5000")
	if err := st.Tx(context.Background(), func(tx *store.Tx) error { return tx.Event("T1", "report", "old evidence") }); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := h.run("status", "--detail", "--json", "T1"); !strings.Contains(out, `"report": ""`) {
		t.Fatalf("a running attempt showed an old report: %s", out)
	}
}
