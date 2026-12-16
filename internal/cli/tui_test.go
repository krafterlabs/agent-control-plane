package cli

import (
	"context"
	"testing"

	"acp/internal/app"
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
