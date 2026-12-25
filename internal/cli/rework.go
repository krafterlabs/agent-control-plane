package cli

import (
	"context"
	"fmt"

	"acp/internal/app"
	"acp/internal/constants"
)

func cmdRework(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("rework", io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	id, err := ticketArg(fs, io)
	if err != nil {
		return ExitUsage, err
	}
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
	if err := a.Sched.Rework(ctx, id, who); err != nil {
		return ExitError, err
	}
	if *operator {
		if err := operatorEvent(ctx, a, id, "rework"); err != nil {
			return ExitError, err
		}
	}
	if _, err := a.Sched.Tick(ctx); err != nil {
		return ExitError, err
	}
	if *asJSON {
		cur, err := getTicket(ctx, a, id)
		if err != nil {
			return ExitError, err
		}
		printJSON(io, map[string]any{"ticket": id, "action": "rework", "state": string(cur.State)})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "reworking %s; dependents were invalidated\n", tk.Label())
	return ExitOK, nil
}
