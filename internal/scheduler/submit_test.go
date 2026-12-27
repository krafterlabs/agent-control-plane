package scheduler

import (
	"strings"
	"testing"
	"time"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
)

func TestSkipSummaryLeavesOutProvidersThatAreNotInstalled(t *testing.T) {
	got := skipSummary(config.Explanation{Candidates: []config.Candidate{
		{Profile: "balanced", Skip: "waiting for a free slot"},
		{Profile: "codex", Skip: "cannot launch: codex is not installed"},
	}})
	if got != "waiting for a free slot" {
		t.Errorf("got %q", got)
	}
}

func TestSubmitKeepsTheNamedProvider(t *testing.T) {
	e := newEnv(t)
	on := true
	p := e.s.Rules.Providers["codex"]
	p.Enabled = &on
	e.s.Rules.Providers["codex"] = p
	b := brief("implementer", task.PriorityNormal, "a/**")
	b.Provider = "codex"
	tk := submit(t, e, b, "o")
	if _, err := e.s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	got := get(t, e, tk.ID)
	if got.Provider != "codex" || got.Brief.Provider != "codex" {
		t.Fatalf("%s runs on %q, asked %q", got.ID, got.Provider, got.Brief.Provider)
	}
	b.Provider = "nope"
	if _, _, err := e.s.Submit(ctx, SubmitRequest{Brief: b, Owner: "o"}); err == nil {
		t.Fatal("an unknown provider was queued")
	}
}

func TestTheAllowListIsKeptForAdmissionAndSchedules(t *testing.T) {
	e := newEnv(t)
	p := e.s.Rules.Providers["claude"]
	p.OptIn = true
	e.s.Rules.Providers["claude"] = p
	held := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	b := brief("implementer", task.PriorityNormal, "b/**")
	b.Allow = []string{"claude"}
	allowed := submit(t, e, b, "o")
	b.Scope = task.Scope{Paths: []string{"c/**"}}
	if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutSchedule(store.Schedule{Name: "s", Owner: "o", Every: time.Hour, Next: e.s.Now(), Brief: b})
	}); err != nil {
		t.Fatal(err)
	}
	due, err := e.s.SubmitDue(ctx)
	if err != nil || len(due) != 1 {
		t.Fatal(due, err)
	}
	if _, err := e.s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{allowed.ID, due[0].ID} {
		if got := get(t, e, id); got.State != task.Running {
			t.Fatalf("allowed ticket: %s %q", got.State, got.Reason)
		}
	}
	if got := get(t, e, held.ID); got.State != task.Queued || !strings.Contains(got.Reason, "opt-in") {
		t.Fatalf("ticket without allow: %s %q", got.State, got.Reason)
	}
}
