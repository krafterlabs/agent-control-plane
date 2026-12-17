package tui

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func drawn(rows []row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.prefix+r.ID)
	}
	return out
}

func TestAgentRows(t *testing.T) {
	tk := func(id, state, owner string) Ticket { return Ticket{ID: id, State: state, Owner: owner} }
	for _, c := range []struct {
		name     string
		tickets  []Ticket
		sessions []Session
		query    string
		want     []string
	}{
		{name: "tickets nest under their owner session",
			tickets:  []Ticket{tk("T1", "running", "ext-1"), tk("T2", "reported", "ext-1")},
			sessions: []Session{{ID: "ext-1", State: "live"}},
			want:     []string{"ext-1", "├─ T1", "└─ T2"}},
		{name: "a session without tickets still shows",
			sessions: []Session{{ID: "ext-1", State: "live"}, {ID: "ext-2", State: "ended"}},
			want:     []string{"ext-1", "ext-2"}},
		{name: "finished tickets show",
			tickets:  []Ticket{tk("T1", "closed", "ext-1"), tk("T2", "failed", "ext-1"), tk("T3", "dropped", "ext-1")},
			sessions: []Session{{ID: "ext-1", State: "ended"}},
			want:     []string{"ext-1", "├─ T1", "├─ T2", "└─ T3"}},
		{name: "owner without a session row is top level",
			tickets: []Ticket{tk("T1", "running", "gone"), tk("T2", "closed", "")},
			want:    []string{"T1", "T2"}},
		{name: "a worker session merges into its ticket and owns at any depth",
			tickets:  []Ticket{tk("T1", "running", "ext-1"), tk("T2", "running", "run-T1"), tk("T3", "running", "run-T2"), tk("T4", "running", "ext-1")},
			sessions: []Session{{ID: "ext-1", State: "live"}, {ID: "run-T1", Ticket: "T1", State: "live"}, {ID: "run-T2", Ticket: "T2", State: "live"}},
			want:     []string{"ext-1", "├─ T1", "│  └─ T2", "│     └─ T3", "└─ T4"}},
		{name: "a worker session whose ticket is gone is its own node",
			sessions: []Session{{ID: "run-T9", Ticket: "T9", State: "ended"}},
			want:     []string{"run-T9"}},
		{name: "self ownership",
			tickets:  []Ticket{tk("T1", "running", "run-T1")},
			sessions: []Session{{ID: "run-T1", Ticket: "T1"}},
			want:     []string{"T1"}},
		{name: "cycle members go to top level and keep their other children",
			tickets:  []Ticket{tk("T3", "running", "run-T2"), tk("T1", "running", "run-T2"), tk("T2", "running", "run-T1")},
			sessions: []Session{{ID: "run-T1", Ticket: "T1"}, {ID: "run-T2", Ticket: "T2"}},
			want:     []string{"T1", "T2", "└─ T3"}},
		{name: "live nodes sort before ended ones at every level",
			tickets:  []Ticket{tk("T1", "dropped", "ext-1"), tk("T2", "closed", "ext-2"), tk("T3", "running", "ext-2")},
			sessions: []Session{{ID: "ext-1", State: "ended"}, {ID: "ext-2", State: "live"}},
			want:     []string{"ext-2", "├─ T3", "└─ T2", "ext-1", "└─ T1"}},
		{name: "an ended session with running work sorts as live",
			tickets:  []Ticket{tk("T1", "closed", "ext-1"), tk("T2", "running", "ext-2")},
			sessions: []Session{{ID: "ext-1", State: "ended"}, {ID: "ext-2", State: "ended"}},
			want:     []string{"ext-2", "└─ T2", "ext-1", "└─ T1"}},
		{name: "queued and stale tickets are in the same list",
			tickets:  []Ticket{tk("T1", "queued", "ext-1"), tk("T2", "stale", "")},
			sessions: []Session{{ID: "ext-1", State: "live"}},
			want:     []string{"ext-1", "└─ T1", "T2"}},
		{name: "a queued ticket with shown children shows as their parent",
			tickets:  []Ticket{tk("T1", "queued", ""), tk("T2", "running", "run-T1")},
			sessions: []Session{{ID: "run-T1", Ticket: "T1"}},
			want:     []string{"T1", "└─ T2"}},
		{name: "filter keeps matches and their ancestors",
			tickets:  []Ticket{{ID: "T1", State: "running", Owner: "ext-1", Name: "docs"}, {ID: "T2", State: "running", Owner: "run-T1", Name: "needle"}, {ID: "T3", State: "running", Owner: "ext-1", Name: "other"}},
			sessions: []Session{{ID: "ext-1", State: "live"}, {ID: "run-T1", Ticket: "T1"}, {ID: "ext-2", State: "ended"}},
			query:    "needle",
			want:     []string{"ext-1", "└─ T1", "   └─ T2"}},
		{name: "filter reaches a session",
			sessions: []Session{{ID: "ext-1", Role: "orchestrator", State: "live"}, {ID: "ext-2", Role: "driver", State: "ended"}},
			query:    "orchestr",
			want:     []string{"ext-1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := drawn(agentRows(Snapshot{Tickets: c.tickets, Sessions: c.sessions}, c.query, Theme{}.glyphs(), BUCKET_ALL))
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func TestAgentRowsASCII(t *testing.T) {
	got := drawn(agentRows(Snapshot{
		Tickets:  []Ticket{{ID: "T1", State: "running", Owner: "ext-1"}, {ID: "T2", State: "running", Owner: "run-T1"}, {ID: "T3", State: "running", Owner: "ext-1"}},
		Sessions: []Session{{ID: "ext-1", State: "live"}, {ID: "run-T1", Ticket: "T1"}}}, "", Theme{ASCII: true}.glyphs(), BUCKET_ALL))
	want := []string{"ext-1", "|- T1", "|  `- T2", "`- T3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func treeSample() Snapshot {
	return Snapshot{At: t0, Host: "tmux", Sessions: []Session{
		{ID: "ext-2033-32819", Role: "orchestrator", State: "ended"},
		{ID: "ext-597066-6703603", Role: "orchestrator", State: "live"},
	}, Tickets: []Ticket{
		{ID: "T1", State: "dropped", Role: "implementer", Name: "remove-act", Owner: "ext-2033-32819"},
		{ID: "T2", State: "running", Role: "implementer", Name: "agents tree", Owner: "ext-597066-6703603", Attempt: "att-2"},
		{ID: "T3", State: "reported", Role: "reviewer", Name: "review it", Owner: "ext-597066-6703603", Attempt: "att-3"},
	}}
}

func TestAgentsPaneRendersSessionsWithTheirWord(t *testing.T) {
	for _, sz := range sizes {
		if sz[1] < 12 {
			continue
		}
		m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, sz[0], sz[1])
		out := m.Render()
		for _, want := range []string{"live", "ended"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: %q missing:\n%s", sz, want, out)
			}
		}
	}
}

func TestNestedRowShowsRoleWhenThereIsRoom(t *testing.T) {
	m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, 200, 40)
	out := m.Render()
	for name, role := range map[string]string{"agents tree": "implementer", "review it": "reviewer", "remove-act": "implementer"} {
		found := false
		for _, l := range strings.Split(out, "\n") {
			found = found || strings.Contains(l, name) && strings.Contains(l, role)
		}
		if !found {
			t.Errorf("no row with %q and %q:\n%s", name, role, out)
		}
	}
}

func TestNestedRowKeepsProviderAndElapsed(t *testing.T) {
	for _, sz := range [][2]int{{100, 28}, {140, 40}} {
		s := treeSample()
		s.Tickets[1].Provider, s.Tickets[1].StartedAt = "claude", t0.Add(-5*time.Second)
		m, _, _ := newModel(t, s, Theme{NoColor: true}, sz[0], sz[1])
		var line string
		for _, l := range strings.Split(m.Render(), "\n") {
			if strings.Contains(l, "├─ RUN") {
				line = strings.Split(l, "││")[0]
			}
		}
		if !strings.Contains(line, "Claude Code") || !strings.Contains(line, "5s") {
			t.Errorf("%v: nested row lost provider or elapsed time: %q", sz, line)
		}
	}
}

func TestAgentsCountAndSummaryLeaveSessionsOut(t *testing.T) {
	m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, 140, 40)
	if out := m.Render(); !strings.Contains(out, "[All 3]") {
		t.Errorf("sessions were counted as tickets:\n%s", out)
	}
}

func TestSelectionWalksSessionsAndTickets(t *testing.T) {
	m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, 140, 40)
	for _, step := range []struct{ key, want string }{{"", "T2"}, {"up", "ext-597066-6703603"}, {"up", "ext-597066-6703603"}, {"down", "T2"}, {"down", "T3"}, {"down", "ext-2033-32819"}, {"down", "T1"}, {"down", "T1"}} {
		if step.key != "" {
			drive(m, key(step.key))
		}
		if got, ok := m.selected(); !ok || got.ID != step.want {
			t.Fatalf("after %q selected %q, want %s", step.key, got.ID, step.want)
		}
	}
}

func TestSelectionSurvivesANewSnapshot(t *testing.T) {
	m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, 140, 40)
	drive(m, key("down"))
	if got, _ := m.selected(); got.ID != "T3" {
		t.Fatalf("setup selected %q, want the second ticket T3", got.ID)
	}
	drive(m, SnapshotMsg{Snap: treeSample()})
	if got, _ := m.selected(); got.ID != "T3" {
		t.Fatalf("a new snapshot moved the selection to %q, want T3", got.ID)
	}
	drive(m, key("x"))
	if m.modal == nil || m.modal.req.ID != "T3" || m.modal.req.Attempt != "att-3" {
		t.Fatalf("drop does not target the selected ticket: %+v", m.modal)
	}
}

func TestFilterSelectsTheMatchNotItsAncestor(t *testing.T) {
	s := Snapshot{At: t0, Host: "tmux", Sessions: []Session{{ID: "run-T1", Ticket: "T1", State: "live"}}, Tickets: []Ticket{
		{ID: "T1", State: "running", Name: "parent"},
		{ID: "T2", State: "running", Name: "needle", Owner: "run-T1"},
	}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 140, 40)
	m.sel = ""
	drive(m, key("/"))
	m.filter.SetValue("needle")
	if got, _ := m.selected(); got.ID != "T2" {
		t.Fatalf("selected %q, want T2", got.ID)
	}
}

func TestSessionRowsCannotBeFailedOrDropped(t *testing.T) {
	s := Snapshot{At: t0, Host: "tmux", Sessions: []Session{{ID: "ext-1", Role: "orchestrator", State: "live"}}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 140, 40)
	for _, k := range []string{"x", "f", "down", "x", "f"} {
		drive(m, key(k))
		if m.modal != nil {
			t.Fatalf("%s opened a close dialog for %+v", k, m.modal.req)
		}
	}
}

func TestFinishedTicketDetailOpensFromTheTree(t *testing.T) {
	m, _, _ := newModel(t, treeSample(), Theme{NoColor: true}, 140, 40)
	for _, k := range []string{"down", "down", "down", "enter"} {
		drive(m, key(k))
	}
	if out := m.Render(); !strings.Contains(out, "remove-act") || !strings.Contains(out, "DROP [#####] dropped") {
		t.Errorf("detail of the dropped ticket missing:\n%s", out)
	}
	drive(m, key("x"))
	if m.modal != nil || m.notice != "remove-act is already dropped" {
		t.Errorf("modal %v notice %q", m.modal, m.notice)
	}
}

func TestSessionStringsAreSanitized(t *testing.T) {
	got := cleanSnapshot(Snapshot{Sessions: []Session{{ID: "ext\x1b[31m-1", Role: "orch\x07", Ticket: "T\n1", State: "live\x1b[0m"}}})
	want := []Session{{ID: "ext-1", Role: "orch", Ticket: "T 1", State: "live"}}
	if !reflect.DeepEqual(got.Sessions, want) {
		t.Errorf("got %+v, want %+v", got.Sessions, want)
	}
}

func TestFilterMatchesTheStateWordOnScreen(t *testing.T) {
	for state, label := range stateLabels {
		if !matches(ticketRow(Ticket{ID: "T1", State: state}), strings.ToLower(label.word)) {
			t.Errorf("state %q is displayed as %q but filtering for that word hides it", state, label.word)
		}
		if !matches(ticketRow(Ticket{ID: "T1", State: state}), state) {
			t.Errorf("filtering by the raw state %q stopped working", state)
		}
	}
	if matches(ticketRow(Ticket{ID: "T1", State: "running"}), "done") {
		t.Error("a running ticket matched the DONE filter")
	}
}

func TestFinishedTicketsAreHiddenUntilAskedFor(t *testing.T) {
	s := Snapshot{At: t0, Host: "tmux", Sessions: []Session{
		{ID: "ext-old", Role: "orchestrator", State: "ended"},
		{ID: "ext-now", Role: "orchestrator", State: "live"},
	}, Tickets: []Ticket{
		{ID: "T1", State: "dropped", Name: "was-dropped", Owner: "ext-old"},
		{ID: "T2", State: "running", Name: "is-running", Owner: "ext-now"},
		{ID: "T3", State: "closed", Name: "was-closed", Owner: "ext-now"},
		{ID: "T4", State: "failed", Name: "was-failed", Owner: "ext-now"},
	}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 160, 40)
	m.bucket, m.rowsOK = BUCKET_ACTIVE, false
	check := func(when string, shown, hidden []string) {
		t.Helper()
		pane := m.Render()
		for _, w := range shown {
			if !strings.Contains(pane, w) {
				t.Errorf("%s: %q missing:\n%s", when, w, pane)
			}
		}
		for _, w := range hidden {
			if strings.Contains(pane, w) {
				t.Errorf("%s: %q should be hidden:\n%s", when, w, pane)
			}
		}
	}
	finished := []string{"was-dropped", "was-closed", "was-failed", "ext-old"}
	check("default", []string{"is-running", "ext-now", "[Active 1]", "1 agent running"}, finished)
	drive(m, key("a"))
	check("after a", append(finished, "is-running", "[All 4]"), nil)
	drive(m, key("a"))
	check("after a again", []string{"is-running"}, finished)
	drive(m, key("/"))
	m.filter.SetValue("done")
	check("filtering", []string{"was-closed"}, []string{"was-dropped", "was-failed"})
}

func TestOnlyFinishedTicketsSaysHowToSeeThem(t *testing.T) {
	s := Snapshot{At: t0, Host: "tmux", Tickets: []Ticket{{ID: "T1", State: "closed"}, {ID: "T2", State: "dropped"}}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 160, 40)
	m.bucket, m.rowsOK = BUCKET_ACTIVE, false
	pane := m.Render()
	if !strings.Contains(pane, "Nothing is running right now") || !strings.Contains(pane, "Done 1") {
		t.Errorf("empty pane does not point to the finished tickets:\n%s", pane)
	}
}

func TestNewModelHidesFinishedTickets(t *testing.T) {
	if New(nil, nil, Theme{}).bucket != BUCKET_ACTIVE {
		t.Error("finished tickets must be hidden until a is pressed")
	}
}
