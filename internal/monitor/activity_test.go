package monitor

import (
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
)

func TestActivityPrefersHooksAndLabelsPaneHints(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	running := task.Ticket{ID: "T1", State: task.Running, Attempt: "a2"}
	hook := map[string]store.ActivityRow{"T1": {Ticket: "T1", Attempt: "a2", State: constants.ACTIVITY_IDLE, TS: at}}
	oldHook := map[string]store.ActivityRow{"T1": {Ticket: "T1", Attempt: "a1", State: constants.ACTIVITY_WORKING, TS: at}}
	tests := []struct {
		name  string
		t     task.Ticket
		rows  map[string]store.ActivityRow
		hint  string
		want  types.Activity
		paneQ bool
	}{
		{"hook for the current attempt wins", running, hook, constants.ACTIVITY_WAITING_INPUT,
			types.Activity{State: constants.ACTIVITY_IDLE, Source: constants.ACTIVITY_SOURCE_HOOK, Since: at}, false},
		{"hook from an older attempt is ignored", running, oldHook, "",
			types.Activity{State: constants.ACTIVITY_UNKNOWN}, true},
		{"pane hint is labelled a heuristic", running, nil, constants.ACTIVITY_WAITING_INPUT,
			types.Activity{State: constants.ACTIVITY_WAITING_INPUT, Source: constants.ACTIVITY_SOURCE_PANE, Heuristic: true}, true},
		{"no signal is unknown", running, nil, "",
			types.Activity{State: constants.ACTIVITY_UNKNOWN}, true},
		{"an unrecognised hint is unknown", running, nil, "sleeping",
			types.Activity{State: constants.ACTIVITY_UNKNOWN}, true},
		{"reported and uncertain tickets are live", task.Ticket{ID: "T1", State: task.Reported, Attempt: "a2"}, hook, "",
			types.Activity{State: constants.ACTIVITY_IDLE, Source: constants.ACTIVITY_SOURCE_HOOK, Since: at}, false},
		{"queued tickets have no activity", task.Ticket{ID: "T1", State: task.Queued}, hook, constants.ACTIVITY_IDLE,
			types.Activity{}, false},
		{"closed tickets have no activity", task.Ticket{ID: "T1", State: task.Closed, Attempt: "a2"}, hook, "",
			types.Activity{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Activity(tc.t, tc.rows, tc.hint); got != tc.want {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
			if got := NeedsPaneHint(tc.t, tc.rows); got != tc.paneQ {
				t.Fatalf("NeedsPaneHint %v want %v", got, tc.paneQ)
			}
		})
	}
}
