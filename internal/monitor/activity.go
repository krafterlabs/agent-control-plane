package monitor

import (
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
)

func Activity(t task.Ticket, rows map[string]store.ActivityRow, hint string) types.Activity {
	if !live(t.State) {
		return types.Activity{}
	}
	if r, ok := hookRow(t, rows); ok {
		return types.Activity{State: r.State, Source: constants.ACTIVITY_SOURCE_HOOK, Since: r.TS, Tool: r.Tool}
	}
	switch hint {
	case constants.ACTIVITY_IDLE, constants.ACTIVITY_WORKING, constants.ACTIVITY_WAITING_INPUT:
		return types.Activity{State: hint, Source: constants.ACTIVITY_SOURCE_PANE, Heuristic: true}
	}
	return types.Activity{State: constants.ACTIVITY_UNKNOWN}
}

func NeedsPaneHint(t task.Ticket, rows map[string]store.ActivityRow) bool {
	if !live(t.State) || t.Attempt == "" {
		return false
	}
	_, ok := hookRow(t, rows)
	return !ok
}

func live(s task.State) bool {
	return s == task.Running || s == task.Reported || s == task.Uncertain
}

func hookRow(t task.Ticket, rows map[string]store.ActivityRow) (store.ActivityRow, bool) {
	r, ok := rows[t.ID]
	return r, ok && t.Attempt != "" && r.Attempt == t.Attempt
}
