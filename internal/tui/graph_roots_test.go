package tui

import (
	"testing"
	"time"

	"acp/internal/types"
)

const (
	rootA = "ext-100-1"
	rootB = "ext-200-2"
)

func twoRoots() Snapshot {
	return Snapshot{At: t0, Host: "tmux",
		Sessions: []Session{
			{ID: rootA, Role: "orchestrator", State: "live", App: "claude", Dir: "/w/shop", PID: 100},
			{ID: rootB, Role: "orchestrator", State: "live", App: "codex", Dir: "/w/blog", PID: 200},
			{ID: "run-Ta2", Ticket: "Ta2", State: "live"},
		},
		Tickets: []Ticket{
			{ID: "Ta1", Name: "schema", State: "closed", Owner: rootA},
			{ID: "Ta2", Name: "api", State: "running", Owner: rootA, Deps: []string{"Ta1"}, Layer: 1, StartedAt: t0.Add(-12 * time.Minute),
				Activity: types.Activity{State: "working"}},
			{ID: "Tg1", Name: "grandchild", State: "queued", Owner: "run-Ta2"},
			{ID: "Tb1", Name: "post", State: "running", Owner: rootB, Deps: []string{"Ta2"}, Layer: 2},
			{ID: "Tb2", Name: "feed", State: "closed", Owner: rootB},
			{ID: "Tz1", Name: "stray", State: "queued"},
		}}
}

func graphScreen(t *testing.T, s Snapshot, w, h int) *Model {
	t.Helper()
	m, _, _ := newModel(t, s, Theme{NoColor: true}, w, h)
	m.bucket = BUCKET_ACTIVE
	drive(m, key("2"))
	return m
}

func TestGraphShowsOneOrchestratorAtATime(t *testing.T) {
	m := graphScreen(t, twoRoots(), 200, 40)
	out := m.Render()
	wants(t, out, []string{"Graph 1/3", "shop", "schema", "api", "grandchild"}, []string{"post", "feed", "stray"})
	drive(m, key("]"))
	out = m.Render()
	wants(t, out, []string{"Graph 2/3", "blog", "post", "feed"}, []string{"schema", "grandchild", "stray"})
	drive(m, key("]"))
	wants(t, m.Render(), []string{"Graph 3/3", "no orchestrator", "stray"}, []string{"post", "schema"})
	drive(m, key("]"))
	wants(t, m.Render(), []string{"Graph 1/3"}, nil)
	drive(m, key("["))
	wants(t, m.Render(), []string{"Graph 3/3"}, nil)
}

func TestWorkThatWaitsOnAnotherOrchestratorsTicketStaysInItsOwnGraph(t *testing.T) {
	m := graphScreen(t, twoRoots(), 200, 40)
	drive(m, key("]"))
	wants(t, m.Render(), []string{"post", "waits for api"}, []string{"schema"})
}

func TestArrowKeysSelectBoxesAndEnterOpensAFinishedTicket(t *testing.T) {
	m := graphScreen(t, twoRoots(), 200, 40)
	selectedIs(t, m, "Ta2")
	drive(m, key("up"))
	selectedIs(t, m, "Ta1")
	drive(m, key("enter"))
	if !m.detail || m.view != VIEW_GRAPH {
		t.Fatalf("enter must open details on the graph screen: detail %v view %q", m.detail, m.view)
	}
	if got := m.detailTitle(); got != "schema" {
		t.Fatalf("the Active filter hides finished tickets on Agents, but the graph must show the one that was selected: %q", got)
	}
	drive(m, key("esc"))
	if m.detail || m.view != VIEW_GRAPH {
		t.Fatalf("esc must go back to the graph: detail %v view %q", m.detail, m.view)
	}
}

func TestSearchJumpsToAnAgentUnderAnotherOrchestrator(t *testing.T) {
	m := graphScreen(t, twoRoots(), 200, 40)
	drive(m, key("/"))
	for _, c := range "feed" {
		drive(m, key(string(c)))
	}
	if m.view != VIEW_GRAPH {
		t.Fatalf("search must stay on the graph, view %q", m.view)
	}
	wants(t, m.Render(), []string{"Graph 2/3", "feed"}, []string{"schema"})
	selectedIs(t, m, "Tb2")
	drive(m, key("enter"))
	drive(m, key("enter"))
	if got := m.detailTitle(); got != "feed" {
		t.Fatalf("got %q", got)
	}
	drive(m, key("esc"))
	drive(m, key("esc"))
	if m.filter.Value() != "" {
		t.Fatal("esc must clear the search")
	}
}

func TestGraphBoxSaysWhatTheWorkerIsDoingNow(t *testing.T) {
	m := graphScreen(t, twoRoots(), 200, 40)
	wants(t, m.Render(), []string{"running for 12m, busy"}, nil)
}

func TestSelectionFollowsTheScreenAndSurvivesRefresh(t *testing.T) {
	s := twoRoots()
	for i := 0; i < 8; i++ {
		s.Tickets = append(s.Tickets, Ticket{ID: "Tm" + string(rune('a'+i)), Name: "more", State: "running", Owner: rootA})
	}
	m := graphScreen(t, s, 200, 14)
	for i := 0; i < 8; i++ {
		drive(m, key("down"))
	}
	m.Render()
	if m.gscroll == 0 {
		t.Fatal("the view did not scroll to the selected box")
	}
	sel := m.gsel
	m.Update(SnapshotMsg{Snap: s})
	if m.gsel != sel {
		t.Fatalf("a refresh moved the selection from %q to %q", sel, m.gsel)
	}
	wants(t, m.Render(), []string{"─ > "}, nil)
}

func TestGraphWithNoTicketsStillRenders(t *testing.T) {
	m := graphScreen(t, Snapshot{At: t0}, 100, 20)
	drive(m, key("down"))
	drive(m, key("]"))
	drive(m, key("enter"))
	wants(t, m.Render(), []string{"No tickets yet"}, nil)
}

func selectedIs(t *testing.T, m *Model, id string) {
	t.Helper()
	if m.gsel != ticketKey(id) {
		t.Fatalf("selected %q, want %q", m.gsel, ticketKey(id))
	}
	wants(t, m.Render(), []string{"─ > "}, nil)
}
