package cli

import (
	"context"
	"fmt"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/task"
	"acp/internal/utils"
)

func cmdPriority(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("priority", io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() != 2 {
		return ExitUsage, usageError{constants.PRIORITY_USAGE}
	}
	pri, err := task.ParsePriority(fs.Arg(1))
	if err != nil {
		return ExitUsage, usageError{err.Error()}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	who, err := ticketCaller(ctx, a, io, *operator)
	if err != nil {
		return ExitError, err
	}
	tk, err := resolveTicket(ctx, a, fs.Arg(0))
	if err != nil {
		return ExitError, err
	}
	if err := a.Sched.Prioritize(ctx, tk.ID, who, *operator, pri); err != nil {
		return ExitError, err
	}
	if *asJSON {
		printJSON(io, map[string]any{"ticket": tk.ID, "priority": fs.Arg(1)})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "%s is now %s priority\n", utils.Safe(tk.Label()), fs.Arg(1))
	return ExitOK, nil
}
