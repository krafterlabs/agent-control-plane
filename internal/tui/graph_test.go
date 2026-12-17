package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"acp/internal/types"
)

func diamond() Snapshot {
	return Snapshot{At: t0, Host: "tmux",
		Sessions: []Session{{ID: "ext-597066-6703603", Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 597066}},
		Tickets: []Ticket{
			{ID: "Taaa", Name: "schema", State: "closed", Owner: "ext-597066-6703603"},
			{ID: "Tbbb", Name: "api", State: "closed", Owner: "ext-597066-6703603", Deps: []string{"Taaa"}, Layer: 1},
			{ID: "Tccc", Name: "ui", State: "running", Owner: "ext-597066-6703603", Deps: []string{"Taaa"}, Layer: 1},
			{ID: "Tddd", Name: "release", State: "queued", Owner: "ext-597066-6703603", Deps: []string{"Tbbb", "Tccc"}, Layer: 2},
		}}
}

func graphText(t *testing.T, s Snapshot) string {
	t.Helper()
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 200, 40)
	return strings.Join(m.graphLines(198), "\n")
}

func TestGraphDrawsBoxesLeftToRightWithEveryArrow(t *testing.T) {
	want := strings.TrimPrefix(`
╭─ > pid 597066 ─────────────────────────╮      ╭─ ticket ───────────────────────────────╮      ╭─ ticket ───────────────────────────────╮      ╭─ ticket ───────────────────────────────╮
│ live   shop                            │─────▶│ DONE   schema                          │──┬──▶│ RUN    ui                              │─────▶│ WAIT   release                         │
│ orchestrator · Claude Code             │      │                                        │  │   │                                        │      │                                        │
│ 4 tickets, 1 running                   │      │                                        │  │   │                                        │      │ waits for ui                           │
╰────────────────────────────────────────╯      ╰────────────────────────────────────────╯  │   ╰────────────────────────────────────────╯      ╰────────────────────────────────────────╯
                                                                                            │   ╭─ ticket ───────────────────────────────╮      ╭─ ticket ───────────────────────────────╮
                                                                                            └──▶│ DONE   api                             │─────▶│ WAIT   release  (also above)           │
                                                                                                │                                        │      │                                        │
                                                                                                │                                        │      │ waits for ui                           │
                                                                                                ╰────────────────────────────────────────╯      ╰────────────────────────────────────────╯`, "\n")
	if got := graphText(t, diamond()); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestGraphExpandsASharedTicketOnce(t *testing.T) {
	s := diamond()
	s.Tickets = append(s.Tickets, Ticket{ID: "Teee", Name: "announce", State: "queued", Owner: "ext-597066-6703603", Deps: []string{"Tddd"}, Layer: 3})
	if n := strings.Count(graphText(t, s), "announce"); n != 1 {
		t.Fatalf("a ticket behind a shared prerequisite was drawn %d times", n)
	}
}

func TestGraphSurvivesCycles(t *testing.T) {
	s := Snapshot{At: t0, Tickets: []Ticket{
		{ID: "TX", Name: "ex", State: "running", Owner: "run-TY", Deps: []string{"TY"}},
		{ID: "TY", Name: "why", State: "running", Owner: "run-TX", Deps: []string{"TX"}},
	}, Sessions: []Session{{ID: "run-TX", Ticket: "TX"}, {ID: "run-TY", Ticket: "TY"}}}
	out := graphText(t, s)
	if !strings.Contains(out, "ex") || !strings.Contains(out, "why") {
		t.Fatalf("tickets in a cycle disappeared:\n%s", out)
	}
}

func TestGraphInASCII(t *testing.T) {
	m, _, _ := newModel(t, diamond(), Theme{NoColor: true, ASCII: true}, 200, 40)
	for _, r := range strings.Join(m.graphLines(198), "\n") {
		if r > 127 {
			t.Fatalf("non-ASCII rune %q", r)
		}
	}
}

func TestGraphScrollsSidewaysAndDown(t *testing.T) {
	m, _, _ := newModel(t, diamond(), Theme{NoColor: true}, 88, 40)
	drive(m, key("2"))
	if strings.Contains(m.Render(), "release") {
		t.Fatal("fixture should not fit in 88 columns")
	}
	for i := 0; i < 12; i++ {
		drive(m, key("right"))
	}
	wants(t, m.Render(), []string{"release"}, []string{"orchestrator · Claude Code"})

	tall := diamond()
	for i := 0; i < 6; i++ {
		tall.Tickets = append(tall.Tickets, Ticket{ID: fmt.Sprintf("Tx%d", i), Name: "extra", State: "closed"})
	}
	m, _, _ = newModel(t, tall, Theme{NoColor: true}, 200, 12)
	drive(m, key("2"))
	sel := m.sel
	for i := 0; i < 6; i++ {
		drive(m, key("down"))
	}
	m.Render()
	if m.gscroll == 0 || m.sel != sel {
		t.Fatalf("down on the graph must select further boxes, scroll to them and leave the Agents selection alone: scroll %d sel %q", m.gscroll, m.sel)
	}
}

func TestGraphRenderCostBoundedByVisibleRows(t *testing.T) {
	cost := func(n int) time.Duration {
		s := Snapshot{At: t0, Host: "tmux"}
		for i := 0; i < n; i++ {
			tk := Ticket{ID: fmt.Sprintf("T%04d", i), State: "closed", Name: fmt.Sprintf("task %d", i)}
			if i%5 != 0 {
				tk.Deps, tk.Layer = []string{fmt.Sprintf("T%04d", i-1)}, i%5
			}
			s.Tickets = append(s.Tickets, tk)
		}
		m, _, _ := newModel(t, s, Theme{Dark: true}, 200, 40)
		drive(m, key("2"))
		m.Render()
		start := time.Now()
		for i := 0; i < 30; i++ {
			m.Render()
		}
		return time.Since(start) / 30
	}
	small, big := cost(100), cost(1000)
	t.Logf("graph frame: 100 tickets %v, 1000 tickets %v", small, big)
	if big > 4*small+10*time.Millisecond {
		t.Errorf("graph frame cost grows with tickets: 100 %v, 1000 %v", small, big)
	}
}

func TestBucketCountsAddUp(t *testing.T) {
	m, _, _ := newModel(t, uxSnap(), Theme{NoColor: true}, 180, 40)
	wants(t, m.Render(), []string{"Active 2", "Done 1", "Dropped 1", "Failed 1", "All 5", "2 agents running"}, nil)
}

func TestListShowsAgentsNotTicketIDs(t *testing.T) {
	_, out := screen(t, 180, 40)
	wants(t, out, []string{"SESSION", "pid 41", "pid 77", "build-login"}, []string{"ext-1", "pid-77", "Trun", "Twait"})
}

func TestOwnerIsShownAsAnAgentNotASessionID(t *testing.T) {
	m, _, _ := newModel(t, diamond(), Theme{NoColor: true}, 120, 40)
	text := m.tabText(m.snap.Tickets[0])
	if !strings.Contains(text, "shop (pid 597066)") || strings.Contains(text, "ext-597066") {
		t.Fatalf("owner:\n%s", text)
	}
}

func TestSessionLabels(t *testing.T) {
	for _, c := range []struct {
		s    Session
		want string
	}{
		{Session{ID: "ext-597066-6703603"}, "pid 597066"},
		{Session{ID: "ext-2033-32819"}, "pid 2033"},
		{Session{ID: "pid-40", PID: 40}, "pid 40"},
		{Session{ID: "run-att-06275cae20"}, "run-att-06275cae20"},
		{Session{ID: "ext-manual"}, "ext-manual"},
	} {
		if got := sessionLabel(c.s); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.s, got, c.want)
		}
	}
}

func TestAgesAreShort(t *testing.T) {
	if got := relOrDash(t0.Add(-9*time.Hour-10*time.Second), t0); got != "9h ago" {
		t.Fatalf("got %q", got)
	}
}

func TestDetailValuesWrapUnderTheValue(t *testing.T) {
	s := diamond()
	s.Tickets[0].Scope = "internal/tui/**, internal/cli/**, internal/store/**, internal/session/**"
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 70, 40)
	m.sel, m.detail = ticketKey("Taaa"), true
	for _, l := range strings.Split(m.Render(), "\n") {
		if strings.Contains(l, "internal/session") && !strings.HasPrefix(l, "│"+strings.Repeat(" ", 10)) {
			t.Fatalf("continuation line is not indented under the value: %q", l)
		}
	}
}

func TestNoQuotaNagWhenNothingIsRecorded(t *testing.T) {
	s := uxSnap()
	s.Quota = []QuotaEntry{{Provider: "claude"}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 160, 40)
	wants(t, m.Render(), nil, []string{"quota not recorded"})
}

func TestGraphBoxesSayWhoIsDoingWhatAndHowItWent(t *testing.T) {
	ago := func(d time.Duration) time.Time { return t0.Add(-d) }
	owner := "ext-597066-6703603"
	s := Snapshot{At: t0, Host: "tmux",
		Sessions: []Session{{ID: owner, Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 597066}},
		Tickets: []Ticket{
			{ID: "Taaa", Name: "schema", State: "closed", Owner: owner, Role: "implementer", Provider: "claude", Model: "sonnet", StartedAt: ago(3 * time.Hour), UpdatedAt: ago(2 * time.Hour)},
			{ID: "Tbbb", Name: "api", State: "dropped", Owner: owner, Role: "reviewer", Provider: "claude", Model: "opus", Reason: "superseded", UpdatedAt: ago(time.Hour)},
			{ID: "Tccc", Name: "ui", State: "running", Owner: owner, Role: "implementer", StartedAt: ago(12 * time.Minute)},
			{ID: "Tddd", Name: "release", State: "queued", Owner: owner, Deps: []string{"Taaa", "Tccc"}, Layer: 1},
			{ID: "Teee", Name: "docs", State: "running", Owner: owner, StartedAt: ago(5 * time.Minute), Activity: types.Activity{State: "waiting_input"}},
		}}
	out := graphText(t, s)
	for _, want := range []string{
		"orchestrator · Claude Code", "5 tickets, 2 running",
		"implementer · Claude Code · sonnet", "finished 2h ago",
		"reviewer · Claude Code · opus", "dropped: superseded",
		"running for 12m", "waits for ui", "needs your input",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "waits for schema") {
		t.Errorf("a finished prerequisite is not something to wait for:\n%s", out)
	}
}

func TestGraphPrefersTheReasonOverWaitingUnlessQueued(t *testing.T) {
	byID := map[string]Ticket{"Tapi": {ID: "Tapi", Name: "api", State: "running"}}
	for _, tc := range []struct{ state, reason, want string }{
		{"blocked", "terminal lost", "terminal lost"},
		{"held", "prerequisite is being reworked", "prerequisite is being reworked"},
		{"blocked", "", "waits for api"},
		{"queued", "", "waits for api"},
		{"queued", "waiting for a slot", "waits for api"},
	} {
		got := ticketOutcome(Ticket{State: tc.state, Reason: tc.reason, Deps: []string{"Tapi"}}, byID, t0)
		if got != tc.want {
			t.Errorf("%s with reason %q: got %q, want %q", tc.state, tc.reason, got, tc.want)
		}
	}
}

func manyIndependent(n int) Snapshot {
	s := Snapshot{At: t0, Host: "tmux",
		Sessions: []Session{{ID: "ext-1-1", Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 1}}}
	for i := 0; i < n; i++ {
		s.Tickets = append(s.Tickets, Ticket{ID: fmt.Sprintf("T%02d", i), Name: fmt.Sprintf("job-%02d", i), State: "closed", Owner: "ext-1-1"})
	}
	return s
}

func TestGraphWrapsIndependentTicketsIntoColumns(t *testing.T) {
	m, _, _ := newModel(t, manyIndependent(8), Theme{NoColor: true}, 150, 40)
	lines := m.graphLines(148)
	if len(lines) > 3*GRAPH_BOX_HEIGHT {
		t.Fatalf("8 independent tickets took %d rows; they should fill the width in columns", len(lines))
	}
	out := strings.Join(lines, "\n")
	for i := 0; i < 8; i++ {
		if !strings.Contains(out, fmt.Sprintf("job-%02d", i)) {
			t.Fatalf("job-%02d is missing:\n%s", i, out)
		}
	}
	for _, l := range lines {
		if strWidth(l) > 148 {
			t.Fatalf("a row is %d wide, over the 148 available:\n%s", strWidth(l), l)
		}
	}
}

func TestGraphKeepsFewTicketsInOneColumn(t *testing.T) {
	m, _, _ := newModel(t, manyIndependent(3), Theme{NoColor: true}, 150, 40)
	if got := len(m.graphLines(148)); got != 3*GRAPH_BOX_HEIGHT {
		t.Fatalf("3 tickets drew %d rows, want one stacked column of %d", got, 3*GRAPH_BOX_HEIGHT)
	}
}

func TestGridBoxesKnowTheirColumnForSelectionAndScrolling(t *testing.T) {
	m, _, _ := newModel(t, manyIndependent(8), Theme{NoColor: true}, 150, 40)
	m.graphLines(148)
	g, i := m.graphFix()
	lefts := map[int]bool{}
	for _, k := range g.roots[i].nodes[0].kids {
		lefts[k.left] = true
		if k.top%GRAPH_BOX_HEIGHT != 0 {
			t.Fatalf("%s starts on row %d, not on a box boundary", k.row.ID, k.top)
		}
	}
	if len(lefts) != 3 {
		t.Fatalf("8 boxes sit at %d distinct columns, want 3: %v", len(lefts), lefts)
	}
}

func TestStatusTabSaysWhatWasAskedAndWhatCameBack(t *testing.T) {
	s := diamond()
	s.Tickets[0].StartedAt = t0.Add(-9 * time.Minute)
	s.Tickets[0].UpdatedAt = t0.Add(-2 * time.Minute)
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 150, 40)
	m.loaded = map[string]Detail{"Taaa": cleanDetail(Detail{Task: "Add the schema\x1b[31m for orders", Report: "tests pass; 3 files changed"})}
	got := m.tabText(s.Tickets[0])
	for _, want := range []string{"Took", "7m", "Task", "Add the schema for orders", "Report", "tests pass; 3 files changed"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Status tab lacks %q:\n%s", want, got)
		}
	}
	m.loaded = map[string]Detail{}
	if got := m.tabText(s.Tickets[0]); strings.Contains(got, "Report") {
		t.Fatalf("a ticket whose detail has not loaded must not show an empty Report:\n%s", got)
	}
}

func TestStatusTabLoadsTheDetailOnceWithoutRereadingTheTerminal(t *testing.T) {
	m, _, _ := newModel(t, diamond(), Theme{NoColor: true}, 150, 40)
	m.view, m.detail, m.tab = VIEW_AGENTS, true, 0
	m.rowsOK = false
	if m.loadSelected() == nil {
		t.Fatal("opening the Status tab must load the task and report")
	}
	r, _ := m.selected()
	m.loaded[r.ID] = Detail{Task: "x"}
	if m.loadSelected() != nil {
		t.Fatal("the Status tab must not reload on every refresh; each load reads the terminal")
	}
}
