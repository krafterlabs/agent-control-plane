package cli

import (
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/task"
)

func TestDiff(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	stall := 10 * time.Minute
	old := now.Add(-stall - time.Nanosecond)
	exact := now.Add(-stall)
	item := func(id, name, state, act string, since time.Time, stalled bool) watchItem {
		return watchItem{ID: id, Name: name, State: state, Activity: act, Since: since, Stalled: stalled}
	}
	snap := func(items ...watchItem) snapshot {
		s := snapshot{byID: map[string]watchItem{}}
		for _, it := range items {
			s.byID[it.ID] = it
		}
		return s
	}
	ev := func(id, name, kind, from, to string) watchEvent {
		return watchEvent{Time: now, Ticket: id, Name: name, Kind: kind, From: from, To: to}
	}
	running := string(task.Running)
	tests := []struct {
		name       string
		prev, next snapshot
		want       []watchEvent
	}{
		{name: "quiet", prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false)), next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false))},
		{
			name: "state",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false)),
			next: snap(item("1", "parser", string(task.Reported), constants.ACTIVITY_WORKING, now, false)),
			want: []watchEvent{ev("1", "parser", constants.WATCH_KIND_STATE, running, string(task.Reported))},
		},
		{
			name: "activity",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_IDLE, now, false)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false)),
			want: []watchEvent{ev("1", "parser", constants.WATCH_KIND_ACTIVITY, constants.ACTIVITY_IDLE, constants.ACTIVITY_WORKING)},
		},
		{
			name: "state then activity",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_UNKNOWN, now, false)),
			next: snap(item("1", "parser", string(task.Reported), constants.ACTIVITY_WORKING, now, false)),
			want: []watchEvent{
				ev("1", "parser", constants.WATCH_KIND_STATE, running, string(task.Reported)),
				ev("1", "parser", constants.WATCH_KIND_ACTIVITY, constants.ACTIVITY_UNKNOWN, constants.ACTIVITY_WORKING),
			},
		},
		{
			name: "new ticket",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false), item("2", "other", running, constants.ACTIVITY_IDLE, old, false)),
			want: []watchEvent{ev("2", "other", constants.WATCH_KIND_NEW, "", running)},
		},
		{
			name: "new sorts by name and skips stall",
			next: snap(item("2", "b", running, constants.ACTIVITY_WORKING, old, false), item("1", "a", running, constants.ACTIVITY_WORKING, old, false)),
			want: []watchEvent{ev("1", "a", constants.WATCH_KIND_NEW, "", running), ev("2", "b", constants.WATCH_KIND_NEW, "", running)},
		},
		{
			name: "stall once while running",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, false)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, false)),
			want: []watchEvent{ev("1", "parser", constants.WATCH_KIND_STALLED, constants.ACTIVITY_WORKING, constants.ACTIVITY_WORKING)},
		},
		{
			name: "stall not twice",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, true)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, false)),
		},
		{
			name: "exact stall is not yet",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_IDLE, exact, false)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_IDLE, exact, false)),
		},
		{
			name: "stall only while running",
			prev: snap(item("1", "parser", string(task.Reported), constants.ACTIVITY_WORKING, old, false)),
			next: snap(item("1", "parser", string(task.Reported), constants.ACTIVITY_WORKING, old, false)),
		},
		{
			name: "activity change is not a stall",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_IDLE, old, false)),
			next: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, false)),
			want: []watchEvent{ev("1", "parser", constants.WATCH_KIND_ACTIVITY, constants.ACTIVITY_IDLE, constants.ACTIVITY_WORKING)},
		},
		{
			name: "leaving running is not a stall",
			prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, old, false)),
			next: snap(item("1", "parser", string(task.Blocked), constants.ACTIVITY_WORKING, old, false)),
			want: []watchEvent{ev("1", "parser", constants.WATCH_KIND_STATE, running, string(task.Blocked))},
		},
		{name: "removed ticket", prev: snap(item("1", "parser", running, constants.ACTIVITY_WORKING, now, false))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := diff(tc.prev, tc.next, now, stall)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %+v want %+v", got[i], tc.want[i])
				}
			}
		})
	}
}
