package cli

import (
	"context"
	"fmt"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/task"
)

func resolveTicket(ctx context.Context, a *app.App, ref string) (task.Ticket, error) {
	if a.Store == nil {
		return task.Ticket{ID: ref}, nil
	}
	var ts []task.Ticket
	err := a.Store.View(ctx, func(tx *store.Tx) (err error) { ts, err = tx.List(); return })
	if err != nil {
		return task.Ticket{}, err
	}
	return matchTicket(ref, ts)
}

func matchTicket(ref string, ts []task.Ticket) (task.Ticket, error) {
	var named []task.Ticket
	for _, t := range ts {
		if t.ID == ref {
			return t, nil
		}
		if ref != "" && t.Brief.Name == ref {
			named = append(named, t)
		}
	}
	switch len(named) {
	case 0:
		return task.Ticket{}, fmt.Errorf("no ticket %q", ref)
	case 1:
		return named[0], nil
	}
	var live []task.Ticket
	for _, t := range named {
		if !t.State.Terminal() {
			live = append(live, t)
		}
	}
	if len(live) == 1 {
		return live[0], nil
	}
	return task.Ticket{}, fmt.Errorf("%d tickets are named %q; use one of the ids from `acp status --json`", len(named), ref)
}
