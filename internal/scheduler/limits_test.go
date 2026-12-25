package scheduler

import (
	"strings"
	"testing"
	"time"

	"acp/internal/store"
	"acp/internal/task"
)

func TestLimitsStopARunningWorker(t *testing.T) {
	cases := []struct {
		name    string
		minutes int
		ceiling int
		quota   int
		wait    time.Duration
		want    string
	}{
		{"no limit set", 0, 0, 99, 48 * time.Hour, ""},
		{"within time", 30, 0, 0, 29 * time.Minute, ""},
		{"over time", 30, 0, 0, 30 * time.Minute, "30 minute limit"},
		{"under quota stop", 0, 95, 94, time.Minute, ""},
		{"at quota stop", 0, 95, 95, time.Minute, "quota 95% reached the stop ceiling 95%"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
			if _, err := e.s.Tick(ctx); err != nil {
				t.Fatal(err)
			}
			run := get(t, e, tk.ID)
			prof := e.s.Rules.Profiles[run.Profile]
			prof.MaxMinutes = c.minutes
			e.s.Rules.Profiles[run.Profile] = prof
			prov := e.s.Rules.Providers[run.Provider]
			prov.StopCeilingPct = c.ceiling
			e.s.Rules.Providers[run.Provider] = prov
			*e.clk = e.clk.Add(c.wait)
			if c.quota > 0 {
				e.s.Store.Tx(ctx, func(tx *store.Tx) error {
					return tx.PutQuota(run.Provider, "seven_day", c.quota, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
				})
			}
			if err := e.s.Reconcile(ctx); err != nil {
				t.Fatal(err)
			}
			got := get(t, e, tk.ID)
			if c.want == "" {
				if got.State != task.Running {
					t.Fatalf("stopped: %s %q", got.State, got.Reason)
				}
				return
			}
			if got.State != task.Blocked || !strings.Contains(got.Reason, c.want) {
				t.Fatalf("%s %q", got.State, got.Reason)
			}
			obs, _ := e.host.Inventory(ctx)
			for _, o := range obs {
				if o.Alive && o.AttemptID == got.Attempt {
					t.Fatal("worker still alive")
				}
			}
		})
	}
}

func TestStoppedWorkCanBeReworkedAsItsMessageSays(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	run := get(t, e, tk.ID)
	prof := e.s.Rules.Profiles[run.Profile]
	prof.MaxMinutes = 1
	e.s.Rules.Profiles[run.Profile] = prof
	*e.clk = e.clk.Add(time.Hour)
	if err := e.s.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID).Reason; !strings.Contains(got, "close it as failed, then rework it") {
		t.Fatalf("%q", got)
	}
	if err := e.s.Close(ctx, tk.ID, "o", task.FailedD, "stopped"); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Rework(ctx, tk.ID, "o"); err != nil {
		t.Fatal(err)
	}
}

func TestNothingStartsAtTheStopCeiling(t *testing.T) {
	e := newEnv(t)
	p := e.s.Rules.Providers["claude"]
	p.StopCeilingPct, p.QuotaCeilingPct = 80, 90
	e.s.Rules.Providers["claude"] = p
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutQuota("claude", "five_hour", 80, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
	})
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	if got, err := e.s.Tick(ctx); err != nil || len(got) != 0 {
		t.Fatalf("launched %d %v", len(got), err)
	}
	if got := get(t, e, tk.ID); got.State != task.Queued || !strings.Contains(got.Reason, "stop ceiling 80%") {
		t.Fatalf("%s %q", got.State, got.Reason)
	}
}

func TestSonnetWeekStopsOnlySonnetWorkers(t *testing.T) {
	for model, want := range map[string]task.State{"claude-sonnet-x": task.Blocked, "claude-opus-x": task.Running} {
		e := newEnv(t)
		tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
		e.s.Tick(ctx)
		run := get(t, e, tk.ID)
		prof := e.s.Rules.Profiles[run.Profile]
		prof.Model, prof.ModelRef = model, ""
		e.s.Rules.Profiles[run.Profile] = prof
		p := e.s.Rules.Providers[run.Provider]
		p.StopCeilingPct = 90
		e.s.Rules.Providers[run.Provider] = p
		e.s.Store.Tx(ctx, func(tx *store.Tx) error {
			return tx.PutQuota(run.Provider, "seven_day_sonnet", 95, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
		})
		if err := e.s.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		got := get(t, e, tk.ID)
		if got.State != want {
			t.Errorf("%s: %s", model, got.State)
		}
		if want == task.Blocked && !strings.Contains(got.Reason, "Sonnet week 95%") {
			t.Errorf("%s: %q", model, got.Reason)
		}
	}
}
