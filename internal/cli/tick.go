package cli

import (
	"context"
	"fmt"

	"acp/internal/app"
	"acp/internal/quota"
	"acp/internal/task"
)

func cmdTick(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("tick", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp tick [--json]"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if a.Store == nil {
		if *asJSON {
			printTick(io, nil, 0)
		}
		return ExitOK, nil
	}
	quota.Refresh(ctx, a.Store, a.Paths.State, a.Rules.Providers, io.Getenv, false)
	if err := a.Sched.Reconcile(ctx); err != nil {
		return ExitError, err
	}
	if _, err := a.Sched.SubmitDue(ctx); err != nil {
		fmt.Fprintf(io.Err, "acp tick: %v\n", err)
	}
	launched, err := a.Sched.Tick(ctx)
	if err != nil {
		return ExitError, err
	}
	delivered, err := a.Sched.Deliver(ctx)
	if err != nil {
		return ExitError, err
	}
	if *asJSON {
		printTick(io, launched, delivered)
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "launched %d\n", len(launched))
	if delivered > 0 {
		fmt.Fprintf(io.Out, "delivered %d\n", delivered)
	}
	return ExitOK, nil
}

func printTick(io IO, launched []task.Ticket, delivered int) {
	rows := []map[string]any{}
	for _, t := range launched {
		rows = append(rows, ticketRow(t))
	}
	printJSON(io, map[string]any{"launched": rows, "delivered": delivered})
}
