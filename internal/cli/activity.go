package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/monitor"
	"acp/internal/provider"
	"acp/internal/scheduler"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"

	"acp/internal/constants"
)

func collectActivity(ctx context.Context, a *app.App, ts []task.Ticket) (map[string]types.Activity, error) {
	out := map[string]types.Activity{}
	if a.Store == nil {
		return out, nil
	}
	var rows map[string]store.ActivityRow
	if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { rows, err = tx.Activities(); return }); err != nil {
		return out, err
	}
	adapter := func(p string) string { return a.Rules.Providers[p].Adapter }
	hints := map[string]string{}
	for id := range paneTargets(ts, rows, adapter) {
		if text, err := a.Sess.Read(ctx, scheduler.SessionID(id), constants.ACTIVITY_PANE_LINES); err == nil {
			hints[id] = text
		}
	}
	for _, t := range ts {
		hint := ""
		if text, ok := hints[t.ID]; ok {
			hint = provider.PaneHint(adapter(t.Provider), text)
		}
		if act := monitor.Activity(t, rows, hint); act.State != "" {
			out[t.ID] = act
		}
	}
	return out, nil
}

func activitySummary(act map[string]types.Activity) string {
	counts := map[string]int{}
	heur := 0
	for _, v := range act {
		counts[v.State]++
		if v.Heuristic {
			heur++
		}
	}
	var parts []string
	for _, s := range []string{constants.ACTIVITY_WORKING, constants.ACTIVITY_IDLE, constants.ACTIVITY_WAITING_INPUT, constants.ACTIVITY_UNKNOWN} {
		if counts[s] > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", s, counts[s]))
		}
	}
	if heur > 0 {
		parts = append(parts, fmt.Sprintf("(%d from pane text, heuristic)", heur))
	}
	return strings.Join(parts, " ")
}

func paneTargets(ts []task.Ticket, rows map[string]store.ActivityRow, adapter func(string) string) map[string]bool {
	out := map[string]bool{}
	for _, t := range ts {
		if len(out) == constants.ACTIVITY_PANE_MAX_READS {
			break
		}
		if monitor.NeedsPaneHint(t, rows) && provider.HasPaneHint(adapter(t.Provider)) {
			out[t.ID] = true
		}
	}
	return out
}
