package cli

import (
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/tui"
	"acp/internal/utils"
)

func dashSessions(p session.Proc, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket) []tui.Session {
	byAttempt, bySession := map[string]string{}, map[string]string{}
	for _, t := range ts {
		if t.Attempt != "" {
			byAttempt[t.Attempt] = t.ID
		}
		bySession[task.SessionID(t.ID)] = t.ID
	}
	var out []tui.Session
	for _, s := range ss {
		ticket, ok := byAttempt[s.Attempt]
		if !ok {
			ticket = bySession[s.ID]
		}
		out = append(out, tui.Session{ID: s.ID, Role: utils.SessionRole(s.Role), Ticket: ticket, State: session.Liveness(p, obs, obsErr, s)})
	}
	return out
}
