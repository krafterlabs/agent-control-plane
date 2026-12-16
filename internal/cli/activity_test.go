package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/task"
)

func TestStateJSONShowsActivityForLiveTickets(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	hookRun(h, map[string]string{"ACP_TICKET": "T1"}, "claude", "turn-end")
	st := seedWorker(t, h, "T2", "b1", "777:1")
	_ = st
	code, out, errs := h.run("state", "--json")
	if code != ExitOK {
		t.Fatalf("%d %s", code, errs)
	}
	var got struct {
		Tickets []struct {
			ID       string
			Activity *struct {
				State     string
				Source    string
				Heuristic bool
				Since     string
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	byID := map[string]int{}
	for i, tk := range got.Tickets {
		byID[tk.ID] = i
	}
	a1 := got.Tickets[byID["T1"]].Activity
	if a1 == nil || a1.State != "idle" || a1.Source != "hook" || a1.Heuristic || a1.Since == "" {
		t.Fatalf("T1 activity %+v", a1)
	}
	a2 := got.Tickets[byID["T2"]].Activity
	if a2 == nil || a2.State != "unknown" || a2.Source != "" {
		t.Fatalf("T2 without signals must be unknown: %+v", a2)
	}
}

func TestStateHumanOutputCountsActivity(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	hookRun(h, map[string]string{"ACP_TICKET": "T1"}, "claude", "turn-start")
	_, out, _ := h.run("state")
	if !strings.Contains(out, "activity: working=1") {
		t.Fatalf("human state lacks activity:\n%s", out)
	}
}

func TestPaneReadsSkipUnverifiedAdaptersAndRespectTheCap(t *testing.T) {
	var ts []task.Ticket
	adapters := map[string]string{}
	for i := 0; i < constants.ACTIVITY_PANE_MAX_READS+3; i++ {
		id := fmt.Sprintf("G%02d", i)
		ts = append(ts, task.Ticket{ID: id, State: task.Running, Attempt: "a", Provider: "gem"})
	}
	for i := 0; i < constants.ACTIVITY_PANE_MAX_READS+3; i++ {
		ts = append(ts, task.Ticket{ID: fmt.Sprintf("C%02d", i), State: task.Running, Attempt: "a", Provider: "cl"})
	}
	adapters["gem"], adapters["cl"] = "gemini", "claude"
	got := paneTargets(ts, nil, func(p string) string { return adapters[p] })
	if len(got) != constants.ACTIVITY_PANE_MAX_READS {
		t.Fatalf("read %d panes, cap is %d", len(got), constants.ACTIVITY_PANE_MAX_READS)
	}
	for id := range got {
		if strings.HasPrefix(id, "G") {
			t.Fatalf("read a gemini pane %s that can never give a hint", id)
		}
	}
}

func TestStateReportsAnUnreadableActivityTableAsDegraded(t *testing.T) {
	h := newHarness(t)
	seedWorker(t, h, "T1", "a1", "200:5000")
	p, _ := app.ResolvePaths(func(k string) string { return h.env[k] })
	db, err := sql.Open("sqlite", p.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE activity`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := h.run("state")
	if code != ExitOK || !strings.Contains(out, "degraded: activity unavailable") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}
