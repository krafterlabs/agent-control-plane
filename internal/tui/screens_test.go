package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"acp/internal/types"
)

type roleSpy struct{ got []RoleRequest }

func (*roleSpy) Close(context.Context, CloseRequest) error { return nil }

func (s *roleSpy) SetRole(_ context.Context, r RoleRequest) error {
	s.got = append(s.got, r)
	return nil
}

func uxSnap() Snapshot {
	at := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	return Snapshot{At: at, Host: "tmux",
		Tickets: []Ticket{
			{ID: "Trun", Name: "build-login", State: "running", Role: "implementer", Provider: "claude", Model: "sonnet", Owner: "ext-1", StartedAt: at.Add(-time.Minute)},
			{ID: "Twait", Name: "write-docs", State: "queued", Role: "writer", Provider: "codex", Owner: "ext-1", Deps: []string{"Trun"}, Layer: 1},
			{ID: "Tdone", Name: "old-fix", State: "closed", Role: "implementer", Provider: "claude", Owner: "ext-1"},
			{ID: "Tdrop", Name: "bad-idea", State: "dropped", Role: "reviewer", Provider: "claude", Owner: "ext-1"},
			{ID: "Tfail", Name: "broken-job", State: "failed", Role: "implementer", Provider: "agy", Owner: "ext-1"},
		},
		Sessions: []Session{
			{ID: "ext-1", Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 41, Birth: "41:1"},
			{ID: "pid-77", State: "live", App: "gemini", Dir: "/w/blog", PID: 77, Birth: "77:1"},
		},
		Native: []SubSummary{
			{Parent: "ext-1", Running: 1, Done: 3, Subs: []Sub{{ID: "a1b2c3d4e5", State: "running", Since: at.Add(-3 * time.Minute)}}},
			{Parent: "run-Trun", Running: 1, Subs: []Sub{{ID: "f9e8d7c6b5", State: "running", Since: at.Add(-time.Minute)}}},
		},
	}
}

func screen(t *testing.T, w, h int, keys ...string) (*Model, string) {
	t.Helper()
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, w, h)
	m.bucket = BUCKET_ACTIVE
	m.rowsOK = false
	m.normalizeSelection()
	for _, k := range keys {
		drive(m, key(k))
	}
	return m, m.Render()
}

func wants(t *testing.T, out string, yes, no []string) {
	t.Helper()
	for _, s := range yes {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in:\n%s", s, out)
		}
	}
	for _, s := range no {
		if strings.Contains(out, s) {
			t.Errorf("unexpected %q in:\n%s", s, out)
		}
	}
}

func TestEveryScreenIsNamedOnTheFirstLine(t *testing.T) {
	_, out := screen(t, 160, 40)
	wants(t, strings.SplitN(out, "\n", 2)[0], []string{"1 Agents", "2 Graph", "3 Setup", "4 Config"}, nil)
}

func TestAgentListUsesTheFullWidthUntilDetailsAreOpened(t *testing.T) {
	_, out := screen(t, 200, 40)
	wants(t, out, []string{"build-login"}, []string{"Status Output", "[Status]", "Select a ticket"})
	top := strings.Split(out, "\n")[1]
	if strings.Count(top, "┌") != 1 {
		t.Fatalf("expected one full-width box, got %q", top)
	}
	_, out = screen(t, 200, 40, "j", "enter")
	wants(t, out, []string{"[Status]"}, nil)
	_, out = screen(t, 200, 40, "j", "enter", "esc")
	wants(t, out, nil, []string{"[Status]"})
}

func TestRowsSayWhichAppAndRole(t *testing.T) {
	_, out := screen(t, 180, 40)
	wants(t, out, []string{"APP", "ROLE", "MODEL", "Claude Code", "Codex", "Gemini", "orchestrator", "no role", "implementer", "sonnet", "shop", "blog"}, nil)
}

func TestSubAgentsNestUnderTheirParent(t *testing.T) {
	_, out := screen(t, 180, 40)
	wants(t, out, []string{"sub-agent a1b2c3d4", "sub-agent f9e8d7c6", "3 sub-agents finished"}, nil)
	if strings.Index(out, "f9e8d7c6") < strings.Index(out, "build-login") {
		t.Fatalf("worker's sub-agent is not below the worker:\n%s", out)
	}
}

func TestStatusFiltersAreVisibleAndSwitchWithArrows(t *testing.T) {
	_, out := screen(t, 180, 40)
	wants(t, out, []string{"Active 2", "Done 1", "Dropped 1", "Failed 1", "All 5", "build-login", "write-docs"}, []string{"old-fix", "bad-idea", "broken-job"})
	_, out = screen(t, 180, 40, "right")
	wants(t, out, []string{"old-fix"}, []string{"build-login", "bad-idea"})
	_, out = screen(t, 180, 40, "right", "right")
	wants(t, out, []string{"bad-idea"}, []string{"old-fix"})
	_, out = screen(t, 180, 40, "right", "right", "right")
	wants(t, out, []string{"broken-job"}, []string{"bad-idea"})
	_, out = screen(t, 180, 40, "left")
	wants(t, out, []string{"build-login", "old-fix", "bad-idea", "broken-job"}, nil)
}

func TestGraphNestsATicketUnderWhatItWaitsFor(t *testing.T) {
	_, out := screen(t, 160, 40, "2")
	wants(t, out, []string{"build-login", "write-docs", "─▶"}, []string{"Layer 0"})
}

func TestSetupSaysPerAppWhetherACPIsInjected(t *testing.T) {
	s := uxSnap()
	s.Apps = []AppStatus{
		{Name: "claude", Found: true, Roles: "7/7", Skills: "yes", Hooks: "yes"},
		{Name: "gemini", Found: false, Roles: "0/7", Skills: "no", Hooks: "not supported"},
	}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 160, 40)
	drive(m, key("3"))
	wants(t, m.Render(), []string{"Claude Code", "ready", "7/7", "Gemini", "not on PATH", "not supported", "acp setup -g"}, nil)
}

func TestRoleIsAssignedFromTheList(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	spy := &roleSpy{}
	m.act = spy
	m.sel = "s:pid-77"
	drive(m, key("R"))
	wants(t, m.Render(), []string{"Role for Gemini", "orchestrator", "driver"}, nil)
	drive(m, key("o"))
	if len(spy.got) != 1 || spy.got[0] != (RoleRequest{PID: 77, Birth: "77:1", Role: "orchestrator"}) {
		t.Fatalf("got %+v", spy.got)
	}
}

func TestRolePickerCanBeCancelledAndRemovesARole(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	spy := &roleSpy{}
	m.act = spy
	m.sel = "s:ext-1"
	drive(m, key("R"))
	drive(m, key("esc"))
	if len(spy.got) != 0 || m.picker != nil {
		t.Fatalf("esc must assign nothing: %+v", spy.got)
	}
	drive(m, key("R"))
	drive(m, key("n"))
	if len(spy.got) != 1 || spy.got[0] != (RoleRequest{PID: 41, Birth: "41:1"}) {
		t.Fatalf("got %+v", spy.got)
	}
}

func TestRoleOnAWorkerExplainsWhereItComesFrom(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	m.sel = "t:Trun"
	drive(m, key("R"))
	if m.picker != nil || !strings.Contains(m.notice, "acp launch") {
		t.Fatalf("notice %q", m.notice)
	}
}

func TestSessionRowsAreSelectableAndHaveDetails(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	m.sel = "s:pid-77"
	drive(m, key("enter"))
	wants(t, m.Render(), []string{"/w/blog", "77", "no role", "Press R"}, nil)
}

func TestOutputOfAnExitedWorkerShowsItsReport(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 120, 40)
	m.sel, m.bucket, m.rowsOK, m.detail, m.tab = "t:Tdone", BUCKET_ALL, false, true, 1
	drive(m, DetailMsg{ID: "Tdone", D: Detail{OutputErr: "terminal: target gone", Log: []string{"28 state running->reported", "29 report fixed the login redirect"}}})
	wants(t, m.Render(), []string{"This worker has exited", "fixed the login redirect"}, []string{"target gone", "Unknown"})
}

func TestLongDetailTextWrapsAndScrolls(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 100, 16)
	m.sel, m.detail, m.tab = "t:Trun", true, 3
	lines := []string{strings.Repeat("word ", 40) + "tailword"}
	for i := 0; i < 30; i++ {
		lines = append(lines, "filler")
	}
	lines = append(lines, "lastline")
	drive(m, DetailMsg{ID: "Trun", D: Detail{Log: lines}})
	wants(t, m.Render(), []string{"tailword"}, []string{"lastline"})
	for i := 0; i < 20; i++ {
		drive(m, key("pgdown"))
	}
	wants(t, m.Render(), []string{"lastline"}, []string{"tailword"})
}

func TestQuotaAppearsOnlyOnceRecorded(t *testing.T) {
	s := uxSnap()
	s.Quota = []QuotaEntry{{Provider: "agy"}, {Provider: "claude"}, {Provider: "codex"}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 160, 40)
	wants(t, m.Render(), []string{"agy no reading"}, []string{"Unknown", "quota not recorded"})
	s.Quota[1].Known, s.Quota[1].Percent = true, 47
	drive(m, SnapshotMsg{Snap: s})
	wants(t, m.Render(), []string{"claude 47%"}, []string{"Unknown"})
}

func TestNothingRendersATab(t *testing.T) {
	for _, k := range []string{"1", "2", "3", "4"} {
		if _, out := screen(t, 140, 30, k); strings.Contains(out, "\t") {
			t.Fatalf("screen %s contains a tab", k)
		}
	}
}

func TestLiveAgentsAreCountedApartFromTickets(t *testing.T) {
	s := uxSnap()
	s.Tickets = nil
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 180, 40)
	wants(t, m.Render(), []string{"Active 0", "All 0", "2 agents running"}, nil)
}

func TestUnknownActivityIsNotShownOnTheRow(t *testing.T) {
	s := uxSnap()
	s.Tickets[0].Activity = types.Activity{State: "unknown"}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 180, 40)
	wants(t, m.Render(), []string{"build-login"}, []string{"unknown"})
}

func TestTruncatedColumnsStayASCII(t *testing.T) {
	s := uxSnap()
	s.Tickets[0].Name = strings.Repeat("very-long-name-", 30)
	m, _, _ := newModel(t, s, Theme{NoColor: true, ASCII: true}, 110, 30)
	for _, r := range m.Render() {
		if r == '…' {
			t.Fatalf("ellipsis glyph in ASCII mode:\n%s", m.Render())
		}
	}
}

func TestRolePickerNamesTheProcess(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	m.act = &roleSpy{}
	m.sel = "s:pid-77"
	drive(m, key("R"))
	wants(t, m.Render(), []string{"Process  77", "/w/blog"}, nil)
}

func TestRolePickerDoesNotOpenWhereItCannotBeSeen(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 10)
	m.act = &roleSpy{}
	m.sel = "s:pid-77"
	drive(m, key("R"))
	if m.picker != nil || !strings.Contains(m.notice, "too small") {
		t.Fatalf("picker %v notice %q", m.picker, m.notice)
	}
}
