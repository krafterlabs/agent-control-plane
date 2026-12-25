package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/utils"
)

func cmdSend(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("send", io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() < 2 {
		return ExitUsage, usageError{"usage: acp send [--json] TICKET MESSAGE"}
	}
	id, text := fs.Arg(0), strings.Join(fs.Args()[1:], " ")
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var who string
	if *operator {
		err = dashboardOnly(ctx, io)
	} else {
		who, err = orchestrator(ctx, a, io)
	}
	if err != nil {
		return ExitError, err
	}
	tk, err := resolveTicket(ctx, a, id)
	if err != nil {
		return ExitError, err
	}
	id = tk.ID
	if *operator {
		who = tk.Owner
	}
	mid, err := a.Sched.Message(ctx, id, who, text)
	if err != nil {
		return ExitError, err
	}
	if *operator {
		if err := operatorEvent(ctx, a, id, "send"); err != nil {
			return ExitError, err
		}
	}
	if _, err := a.Sched.Deliver(ctx); err != nil {
		return ExitError, err
	}
	state, reason, err := messageState(ctx, a, id, mid)
	if err != nil {
		return ExitError, err
	}
	if *asJSON {
		printJSON(io, map[string]any{"ticket": id, "message": mid, "state": state, "reason": reason})
		return ExitOK, nil
	}
	switch state {
	case constants.MESSAGE_PENDING:
		fmt.Fprintf(io.Out, "queued message %d for %s; it is delivered at the worker's next idle turn (acp tick, acp launch --wait or another send)\n", mid, tk.Label())
	case constants.MESSAGE_FAILED:
		fmt.Fprintf(io.Out, "message %d for %s failed: %s\n", mid, tk.Label(), utils.Safe(reason))
	default:
		fmt.Fprintf(io.Out, "message %d %s to %s\n", mid, state, tk.Label())
	}
	return ExitOK, nil
}

func messageState(ctx context.Context, a *app.App, id string, mid int64) (state, reason string, err error) {
	err = a.Store.View(ctx, func(tx *store.Tx) error {
		ms, err := tx.Messages(id)
		for _, m := range ms {
			if m.ID == mid {
				state, reason = m.State, m.Reason
			}
		}
		return err
	})
	return
}
