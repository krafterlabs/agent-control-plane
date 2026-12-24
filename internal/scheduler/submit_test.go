package scheduler

import (
	"testing"

	"acp/internal/config"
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
