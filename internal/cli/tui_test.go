package cli

import (
	"context"
	"testing"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
)

func TestDashboardSnapshotCarriesActivity(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	hookRun(h, map[string]string{"ACP_TICKET": "T1"}, "claude", "needs-input")
	getenv := func(k string) string { return h.env[k] }
	a, err := app.Open(context.Background(), getenv, app.Options{NoCreate: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	snap, err := dashSource{a: a, usage: &usageCache{}, getenv: getenv}.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Tickets) != 1 || snap.Tickets[0].Activity.State != "waiting_input" || snap.Tickets[0].Activity.Heuristic {
		t.Fatalf("snapshot tickets %+v", snap.Tickets)
	}
}

func TestDashboardQuotaLeavesTheSonnetWeekOutOfWindowsAndAge(t *testing.T) {
	h, _, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	getenv := func(k string) string { return h.env[k] }
	a, err := app.Open(context.Background(), getenv, app.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	now := time.Now()
	err = a.Store.Tx(context.Background(), func(tx *store.Tx) error {
		if err := tx.PutQuota("claude", constants.QUOTA_POOL_SEVEN_DAY, 40, now, now.Add(time.Hour)); err != nil {
			return err
		}
		return tx.PutQuota("claude", constants.QUOTA_POOL_SEVEN_DAY_SONNET, 90, now.Add(-48*time.Hour), now.Add(time.Hour))
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range (dashSource{a: a, usage: &usageCache{}, getenv: getenv}).quotaEntries(context.Background()) {
		if q.Provider == "claude" {
			if q.Percent != 40 || len(q.Windows) != 1 || now.Sub(q.RecordedAt) > time.Minute {
				t.Fatalf("the Sonnet week leaked into the entry: %+v", q)
			}
			return
		}
	}
	t.Fatal("no claude entry")
}
