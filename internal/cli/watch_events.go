package cli

import (
	"sort"
	"time"

	"acp/internal/constants"
	"acp/internal/task"
)

func diff(prev, next snapshot, now time.Time, stall time.Duration) []watchEvent {
	var out []watchEvent
	for _, t := range next.ordered() {
		p, ok := prev.byID[t.ID]
		if !ok {
			out = append(out, watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_NEW, To: t.State})
			continue
		}
		if p.State != t.State {
			out = append(out, watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_STATE, From: p.State, To: t.State})
		}
		if p.Activity != t.Activity {
			out = append(out, watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_ACTIVITY, From: p.Activity, To: t.Activity})
		}
		if t.State == string(task.Running) && p.Activity == t.Activity && !p.Stalled && stall > 0 && !t.Since.IsZero() && now.Sub(t.Since) > stall {
			out = append(out, watchEvent{Time: now, Ticket: t.ID, Name: t.Name, Kind: constants.WATCH_KIND_STALLED, From: t.Activity, To: t.Activity})
		}
	}
	return out
}

func (s snapshot) ordered() []watchItem {
	out := make([]watchItem, 0, len(s.byID))
	for _, t := range s.byID {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}
