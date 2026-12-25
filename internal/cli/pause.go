package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/utils"
)

func cmdPause(ctx context.Context, args []string, io IO) (int, error) {
	return holdTickets(ctx, args, io, true)
}

func cmdResume(ctx context.Context, args []string, io IO) (int, error) {
	return holdTickets(ctx, args, io, false)
}

func holdTickets(ctx context.Context, args []string, io IO, held bool) (int, error) {
	name, done := "resume", "resumed"
	if held {
		name, done = "pause", "paused"
	}
	fs := newFlags(name, io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	queue := fs.Bool("queue", false, "the whole queue instead of tickets (needs --operator)")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if *queue == (fs.NArg() > 0) {
		return ExitUsage, usageError{"usage: acp " + name + " [--json] [--operator] (TICKET... | --queue)"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if *queue && !*operator {
		return ExitError, constants.ERR_QUEUE_NEEDS_OPERATOR
	}
	who, err := ticketCaller(ctx, a, io, *operator)
	if err != nil {
		return ExitError, err
	}
	changed := []string{}
	if *queue {
		if err := a.Sched.PauseQueue(ctx, held); err != nil {
			return ExitError, err
		}
		changed = append(changed, "queue")
	}
	var problems []string
	for _, ref := range fs.Args() {
		tk, err := resolveTicket(ctx, a, ref)
		if err == nil {
			err = a.Sched.Hold(ctx, tk.ID, who, *operator, held)
		}
		if err != nil {
			problems = append(problems, ref+": "+err.Error())
			continue
		}
		changed = append(changed, tk.Label())
	}
	if len(changed) > 0 {
		if _, err := a.Sched.Tick(ctx); err != nil {
			return ExitError, err
		}
	}
	if *asJSON {
		printJSON(io, map[string]any{done: changed})
	} else {
		for _, what := range changed {
			fmt.Fprintf(io.Out, "%s %s\n", done, utils.Safe(what))
		}
	}
	if len(problems) > 0 {
		return ExitError, fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return ExitOK, nil
}
