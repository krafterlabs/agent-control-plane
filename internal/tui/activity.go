package tui

import (
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

func ActivityLabel(a types.Activity) (word, token string) {
	if a.State == "" {
		return "", ""
	}
	l, ok := activityLabels[a.State]
	if !ok {
		l = activityLabels[constants.ACTIVITY_UNKNOWN]
	}
	if a.Heuristic {
		return "~" + l.word, l.token
	}
	return l.word, l.token
}

func (m *Model) activityLine(t Ticket) string {
	word, tok := ActivityLabel(t.Activity)
	src := "no signal yet"
	switch {
	case t.Activity.Heuristic:
		src = "heuristic from pane text"
	case t.Activity.Source == constants.ACTIVITY_SOURCE_HOOK:
		src = "provider hook, " + relOrDash(t.Activity.Since, m.snap.At)
	}
	if strings.TrimPrefix(word, "~") != t.Activity.State {
		src = t.Activity.State + ", " + src
	}
	return m.theme.Paint(tok, word) + " (" + src + ")"
}

var activityLabels = map[string]struct{ word, token string }{
	constants.ACTIVITY_WORKING:       {"busy", "RUN"},
	constants.ACTIVITY_IDLE:          {"idle", "WAIT"},
	constants.ACTIVITY_WAITING_INPUT: {"input", "HOLD"},
	constants.ACTIVITY_UNKNOWN:       {"unknown", "STALE"},
}
