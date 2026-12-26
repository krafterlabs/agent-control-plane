package cli

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func TestWatchSettledStates(t *testing.T) {
	for _, s := range []task.State{task.Closed, task.Dropped, task.Failed, task.Reported, task.Blocked, task.Stale} {
		if !watchSettled(string(s)) {
			t.Fatalf("%s should end a watch", s)
		}
	}
	for _, s := range []task.State{task.Running, task.Queued, task.Reserved, task.Uncertain} {
		if watchSettled(string(s)) {
			t.Fatalf("%s should keep a watch running", s)
		}
	}
}

func TestWatchSelect(t *testing.T) {
	closed := task.Ticket{ID: "1", State: task.Closed, Brief: task.Brief{Name: "old"}}
	dropped := task.Ticket{ID: "2", State: task.Dropped, Brief: task.Brief{Name: "gone"}}
	live := task.Ticket{ID: "3", State: task.Running, Brief: task.Brief{Name: "live"}}
	all := []task.Ticket{closed, dropped, live}
	got, err := watchSelect(all, nil, snapshot{})
	if err != nil || len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("default set %+v %v", got, err)
	}
	got, err = watchSelect(all, nil, snapshot{byID: map[string]watchItem{"1": {ID: "1"}}})
	if err != nil || len(got) != 2 {
		t.Fatalf("kept closed %+v %v", got, err)
	}
	got, err = watchSelect(all, []string{"old"}, snapshot{})
	if err != nil || len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("named %+v %v", got, err)
	}
	if _, err = watchSelect(all, []string{"missing"}, snapshot{}); err == nil {
		t.Fatal("missing ticket")
	}
}

func TestWatchUsage(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{
		{"watch", "--interval", "0s"},
		{"watch", "--stall", "0s"},
		{"watch", "--timeout", "0s"},
		{"watch", "--follow", "--timeout", "1s"},
		{"watch", "--interval", "nope"},
		{"watch", "--bogus"},
	} {
		code, _, errs := h.run(args...)
		if code != ExitUsage || errs == "" {
			t.Fatalf("%v: %d %q", args, code, errs)
		}
	}
}

func TestWatchEmpty(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("watch")
	if code != ExitOK || out != "" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestWatchQuotaEvent(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	slept := time.Duration(-1)
	setWatchClock(t, &now, func(_ context.Context, d time.Duration) error {
		slept = d
		return st.Tx(context.Background(), func(tx *store.Tx) error {
			if err := tx.PutQuota("custom", constants.QUOTA_POOL_SEVEN_DAY, 76, now, now.Add(time.Hour)); err != nil {
				return err
			}
			if err := tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: constants.ACTIVITY_WORKING, Event: "turn-start", TS: now}); err != nil {
				return err
			}
			return tx.Move(tk.ID, task.Running, task.Reported, "")
		})
	})
	code, out, errs := h.run("watch", "--interval", "1s", "parser")
	if code != ExitOK || errs != "" || slept != time.Second {
		t.Fatalf("code %d slept %s err %q out %q", code, slept, errs, out)
	}
	if strings.Count(out, " quota ") != 1 {
		t.Fatalf("want one quota event, out:\n%s", out)
	}
	if !strings.Contains(out, "seven_day 76% >= weekly ceiling 70%") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestWatchPrintsChangesThenDone(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	slept := time.Duration(-1)
	setWatchClock(t, &now, func(_ context.Context, d time.Duration) error {
		slept = d
		return st.Tx(context.Background(), func(tx *store.Tx) error {
			if err := tx.PutQuota("claude", constants.QUOTA_POOL_SEVEN_DAY, 76, now, now.Add(time.Hour)); err != nil {
				return err
			}
			if err := tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: constants.ACTIVITY_WORKING, Event: "turn-start", TS: now}); err != nil {
				return err
			}
			return tx.Move(tk.ID, task.Running, task.Reported, "")
		})
	})
	code, out, errs := h.run("watch", "--interval", "1s", "parser")
	want := []string{
		"2026-12-18T12:00:00Z parser state running",
		"2026-12-18T12:00:00Z parser state running -> reported",
		"2026-12-18T12:00:00Z parser activity unknown -> working",
		"2026-12-18T12:00:00Z parser done reported",
	}
	if code != ExitOK || errs != "" || slept != time.Second || strings.Contains(out, tk.ID) {
		t.Fatalf("code %d slept %s err %q out %q", code, slept, errs, out)
	}
	if strings.Join(strings.Split(strings.TrimSuffix(out, "\n"), "\n"), "\n") != strings.Join(want, "\n") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestWatchJSONLines(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setWatchClock(t, &now, func(context.Context, time.Duration) error {
		return st.Tx(context.Background(), func(tx *store.Tx) error {
			return tx.Move(tk.ID, task.Running, task.Blocked, "terminal lost")
		})
	})
	code, out, errs := h.run("watch", "--json", "--interval", "1s", tk.ID)
	if code != ExitOK || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	var got []watchEvent
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		var row struct {
			Time, Ticket, Name, Kind, From, To string
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("%q %v", line, err)
		}
		at, err := time.Parse(time.RFC3339, row.Time)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, watchEvent{Time: at, Ticket: row.Ticket, Name: row.Name, Kind: row.Kind, From: row.From, To: row.To})
	}
	want := []watchEvent{
		{Ticket: tk.ID, Name: "parser", Kind: constants.WATCH_KIND_STATE, From: string(task.Reserved), To: string(task.Running)},
		{Time: now, Ticket: tk.ID, Name: "parser", Kind: constants.WATCH_KIND_STATE, From: string(task.Running), To: string(task.Blocked)},
		{Time: now, Ticket: tk.ID, Name: "parser", Kind: constants.WATCH_KIND_DONE, To: string(task.Blocked)},
	}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	if got[0].Time.IsZero() || got[0].Time.Equal(now) {
		t.Fatalf("the first event must carry the real transition time, got %s", got[0].Time)
	}
	got[0].Time = time.Time{}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %+v want %+v", got[i], want[i])
		}
	}
}

func TestWatchStallOnceThenTimeout(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	var before int
	if err := st.View(context.Background(), func(tx *store.Tx) error {
		ev, err := tx.Events(tk.ID)
		before = len(ev)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: constants.ACTIVITY_WORKING, Event: "turn-start", TS: time.Now().Add(-11 * time.Minute)})
	}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	setWatchClock(t, &now, func(_ context.Context, d time.Duration) error {
		now = now.Add(d)
		return nil
	})
	code, out, errs := h.run("watch", "--interval", "1s", "--stall", "10m", "--timeout", "3s", "parser")
	var after int
	st.View(context.Background(), func(tx *store.Tx) error {
		ev, err := tx.Events(tk.ID)
		after = len(ev)
		return err
	})
	if code != ExitError || !strings.Contains(errs, "timed out") || strings.Contains(out, "done") || strings.Count(out, " stalled ") != 1 || after != before {
		t.Fatalf("code %d events %d->%d err %q out %q", code, before, after, errs, out)
	}
}

func TestWatchEndsWhenTicketBecomesStale(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setWatchClock(t, &now, func(_ context.Context, d time.Duration) error {
		return st.Tx(context.Background(), func(tx *store.Tx) error {
			return tx.Move(tk.ID, task.Running, task.Stale, "dep broken")
		})
	})
	code, out, errs := h.run("watch", "--interval", "1s", "parser")
	if code != ExitOK || errs != "" || !strings.Contains(out, "parser state running -> stale") || !strings.Contains(out, "parser done stale") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestWatchTimeoutOnQueuedExitsQueued(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	_, first, _ := h.run("launch", "--json", "implementer", "--paths", "a", "--text", "first")
	var rec struct{ Ticket string }
	json.Unmarshal([]byte(first), &rec)
	if code, _, errs := h.run("launch", "--json", "--name", "waiter", "--after", rec.Ticket, "implementer", "--paths", "b", "--text", "second"); code != ExitQueued {
		t.Fatalf("launch waiter: %d %q", code, errs)
	}
	now := time.Now()
	setWatchClock(t, &now, func(_ context.Context, d time.Duration) error {
		now = now.Add(d)
		return nil
	})
	code, out, errs := h.run("watch", "--interval", "1ms", "--timeout", "50ms", "waiter")
	if code != ExitQueued || !strings.Contains(errs, "timed out") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestWatchSkipsClosedAndDropped(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "gone")
	st := ledger(t, h)
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(tk.ID, task.Running, task.Dropped, "")
	}); err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("watch")
	if code != ExitOK || out != "" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestWatchDriverMayRun(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(tk.ID, task.Running, task.Reported, "")
	}); err != nil {
		t.Fatal(err)
	}
	h.proc.parent[400], h.proc.parent[350] = 350, 1
	h.proc.birth[350], h.proc.cmd[350], h.pid = "350:9000", []string{"codex"}, 400
	if code, _, errs := h.run("role", "driver"); code != ExitOK {
		t.Fatalf("driver %d %q", code, errs)
	}
	code, out, errs := h.run("watch", "parser")
	if code != ExitOK || errs != "" || !strings.Contains(out, "parser state reported") || !strings.Contains(out, "parser done reported") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func setWatchClock(t *testing.T, now *time.Time, sleep func(context.Context, time.Duration) error) {
	t.Helper()
	prevNow, prevSleep := watchNow, watchSleep
	watchNow = func() time.Time { return *now }
	watchSleep = sleep
	t.Cleanup(func() {
		watchNow, watchSleep = prevNow, prevSleep
	})
}

func launchNamed(t *testing.T, h *harness, name string) task.Ticket {
	t.Helper()
	if code, out, errs := h.run("launch", "--name", name, "implementer", "--paths", "a", "--text", "do it"); code != ExitOK {
		t.Fatalf("launch %s: %d %q %q", name, code, out, errs)
	}
	st := ledger(t, h)
	var got task.Ticket
	if err := st.View(context.Background(), func(tx *store.Tx) error {
		ts, err := tx.List(task.Running)
		if err != nil {
			return err
		}
		for _, tk := range ts {
			if tk.Brief.Name == name {
				got = tk
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got.ID == "" {
		t.Fatalf("no running ticket %s", name)
	}
	return got
}

func TestWatchFollowStaysQuietAndAliveWhenNothingIsLive(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "gone")
	st := ledger(t, h)
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(tk.ID, task.Running, task.Dropped, "")
	}); err != nil {
		t.Fatal(err)
	}
	sleeps := stopWatchAfter(t, 3)
	code, out, _ := h.run("watch", "--json", "--follow")
	if *sleeps != 3 || out != "" || code != ExitError {
		t.Fatalf("code %d sleeps %d out %q", code, *sleeps, out)
	}
}

func TestWatchFollowNeverPrintsDone(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	st := ledger(t, h)
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(tk.ID, task.Running, task.Reported, "")
	}); err != nil {
		t.Fatal(err)
	}
	sleeps := stopWatchAfter(t, 3)
	_, out, _ := h.run("watch", "--follow")
	if *sleeps != 3 || strings.Count(out, "parser state reported") != 1 || strings.Contains(out, " done ") {
		t.Fatalf("sleeps %d out %q", *sleeps, out)
	}
}

func TestWatchFollowExitsWithoutALedger(t *testing.T) {
	h := newHarness(t)
	sleeps := stopWatchAfter(t, 1)
	code, out, errs := h.run("watch", "--follow")
	if code != ExitOK || out != "" || errs != "" || *sleeps != 0 {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func stopWatchAfter(t *testing.T, n int) *int {
	t.Helper()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	sleeps := 0
	setWatchClock(t, &now, func(context.Context, time.Duration) error {
		if sleeps++; sleeps == n {
			return context.Canceled
		}
		return nil
	})
	return &sleeps
}

func TestWatchTicketsLeavesFinishedHistoryInTheLedger(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	gone := launchNamed(t, h, "lexer")
	st := ledger(t, h)
	if err := st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Move(gone.ID, task.Running, task.Dropped, "")
	}); err != nil {
		t.Fatal(err)
	}
	open := launchNamed(t, h, "parser")
	for _, c := range []struct {
		prev snapshot
		want []string
	}{
		{snapshot{}, []string{open.ID}},
		{snapshot{byID: map[string]watchItem{gone.ID: {}}}, []string{open.ID, gone.ID}},
	} {
		var got []string
		if err := st.View(context.Background(), func(tx *store.Tx) error {
			ts, err := watchTickets(tx, nil, c.prev)
			for _, tk := range ts {
				got = append(got, tk.ID)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, c.want) {
			t.Fatalf("got %v want %v", got, c.want)
		}
	}
}
