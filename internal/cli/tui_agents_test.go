package cli

import (
	"reflect"
	"testing"

	"acp/internal/monitor"
	"acp/internal/session"
	"acp/internal/tui"
)

func TestSubSummariesKeepEachSubAgent(t *testing.T) {
	got := subSummaries([]monitor.Parent{
		{Parent: "uuid-1", ACPSession: "ext-1", Running: 1, Done: 2, Source: "hooks", Subs: []monitor.Sub{{ID: "a1", State: monitor.SubRunning}}},
		{Parent: "uuid-2", Stale: 1, Source: "hooks"},
	})
	want := []tui.SubSummary{
		{Parent: "ext-1", Running: 1, Done: 2, Source: "hooks", Subs: []tui.Sub{{ID: "a1", State: "running"}}},
		{Parent: "uuid-2", Stale: 1, Source: "hooks"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestWithRunningAgentsDescribesEnrolledAndAddsTheRest(t *testing.T) {
	in := []tui.Session{
		{ID: "ext-10-1", Role: "orchestrator", State: "live"},
		{ID: "ext-99-1", Role: "orchestrator", State: "ended"},
	}
	births := map[string]string{"ext-10-1": "10:1", "ext-99-1": "99:1"}
	running := []session.Running{{PID: 10, Birth: "10:1", App: "claude"}, {PID: 40, Birth: "40:1", App: "gemini"}}
	got := withRunningAgents(in, births, running, func(pid int) string { return map[int]string{10: "/w/shop", 40: "/w/blog"}[pid] })
	want := []tui.Session{
		{ID: "ext-10-1", Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 10, Birth: "10:1"},
		{ID: "ext-99-1", Role: "orchestrator", State: "ended"},
		{ID: "pid-40", State: "live", App: "gemini", Dir: "/w/blog", PID: 40, Birth: "40:1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestAgentScannerIsOffUnderTheFakeBackend(t *testing.T) {
	for _, c := range []struct {
		backend string
		on      bool
	}{{"", true}, {"tmux", true}, {"fake", false}} {
		got := agentScanner(func(k string) string { return map[string]string{"ACP_BACKEND": c.backend}[k] }) != nil
		if got != c.on {
			t.Errorf("backend %q: scanning %v, want %v", c.backend, got, c.on)
		}
	}
	if agentScanner(func(k string) string { return map[string]string{"ACP_AGENT_SCAN": "off"}[k] }) != nil {
		t.Error("ACP_AGENT_SCAN=off still scans")
	}
}

func TestClipTextKeepsWholeRunes(t *testing.T) {
	if got := clipText("héllo wörld", 5); got != "héllo…" {
		t.Fatalf("got %q", got)
	}
	if got := clipText("short", 5); got != "short" {
		t.Fatalf("got %q", got)
	}
}

func TestRunningAgentsCountsLiveSessionsWithoutATicket(t *testing.T) {
	in := []tui.Session{
		{ID: "a", State: "live"},
		{ID: "b", State: "live", Ticket: "T1"},
		{ID: "c", State: "ended"},
		{ID: "d", State: "live", PID: 7},
	}
	if got := runningAgents(in); got != 2 {
		t.Fatalf("got %d want 2", got)
	}
	if runningAgents(nil) != 0 {
		t.Fatal("none must be 0")
	}
}
