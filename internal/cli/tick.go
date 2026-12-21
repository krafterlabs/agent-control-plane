package cli

import (
	"context"
	"fmt"

	"acp/internal/app"
)

func cmdTick(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("tick", io)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp tick"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if a.Store == nil {
		return ExitOK, nil
	}
	refreshQuota(ctx, a, io.Getenv, false)
	if err := a.Sched.Reconcile(ctx); err != nil {
		return ExitError, err
	}
	launched, err := a.Sched.Tick(ctx)
	if err != nil {
		return ExitError, err
	}
	delivered, err := a.Sched.Deliver(ctx)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "launched %d\n", len(launched))
	if delivered > 0 {
		fmt.Fprintf(io.Out, "delivered %d\n", delivered)
	}
	return ExitOK, nil
}
