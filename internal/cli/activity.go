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

func collectActivity(ctx context.Context, a *app.App, ts []task.Ticket) map[string]types.Activity {
	out := map[string]types.Activity{}
	if a.Store == nil {
		return out
	}
	var rows map[string]store.ActivityRow
	if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { rows, err = tx.Activities(); return }); err != nil {
		rows = nil
	}
	reads := 0
	for _, t := range ts {
		hint := ""
		if monitor.NeedsPaneHint(t, rows) && reads < constants.ACTIVITY_PANE_MAX_READS {
			reads++
			if text, err := a.Sess.Read(ctx, scheduler.SessionID(t.ID), constants.ACTIVITY_PANE_LINES); err == nil {
				hint = provider.PaneHint(a.Rules.Providers[t.Provider].Adapter, text)
			}
		}
		if act := monitor.Activity(t, rows, hint); act.State != "" {
			out[t.ID] = act
		}
	}
	return out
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
