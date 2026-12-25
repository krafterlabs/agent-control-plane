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
