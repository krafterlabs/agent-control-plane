package cli

import (
	"encoding/json"
	"strings"
	"testing"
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
