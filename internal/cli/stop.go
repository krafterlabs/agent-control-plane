package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/task"
)

func cmdStop(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("stop", io)
	asJSON := fs.Bool("json", false, "JSON output")
	all := fs.Bool("all", false, "stop every queued or live ticket this orchestrator owns")
	reason := fs.String("reason", "", "why the work is stopping")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if strings.TrimSpace(*reason) == "" {
		return ExitUsage, usageError{"--reason is required"}
	}
	if *all && fs.NArg() > 0 {
		return ExitUsage, usageError{"--all and tickets are exclusive"}
	}
	if !*all && fs.NArg() == 0 {
		return ExitUsage, usageError{"a ticket or --all is required"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	who, err := orchestrator(ctx, a, io)
	if err != nil {
		return ExitError, err
	}
	targets, skipped, problems, err := ticketsToStop(ctx, a, who, *all, fs.Args())
	if err != nil {
		return ExitError, err
	}
	stopped := []stopRow{}
	for _, tk := range targets {
		if err := a.Sched.Close(ctx, tk.ID, who, task.DroppedD, *reason); err != nil {
			problems = append(problems, tk.Label()+": "+err.Error())
			continue
		}
		stopped = append(stopped, stopRow{Ticket: tk.ID, Name: tk.Label()})
	}
	if len(stopped) > 0 {
		if _, err := a.Sched.Tick(ctx); err != nil {
			return ExitError, err
		}
	}
	if *asJSON {
		if skipped == nil {
			skipped = []stopSkip{}
		}
		printJSON(io, stopResult{Stopped: stopped, Skipped: skipped})
	} else {
		for _, row := range stopped {
			fmt.Fprintf(io.Out, "stopped %s\n", row.Name)
		}
	}
	if len(problems) > 0 {
		return ExitError, fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return ExitOK, nil
}

func ticketsToStop(ctx context.Context, a *app.App, who string, all bool, refs []string) ([]task.Ticket, []stopSkip, []string, error) {
	if all {
		var ts []task.Ticket
		err := a.Store.View(ctx, func(tx *store.Tx) (err error) {
			ts, err = tx.List(task.Queued, task.Reserved, task.Running, task.Reported, task.Blocked, task.Uncertain)
			return
		})
		if err != nil {
			return nil, nil, nil, err
		}
		var mine []task.Ticket
		for _, tk := range ts {
			if tk.Owner == who {
				mine = append(mine, tk)
			}
		}
		return mine, nil, nil, nil
	}
	var targets []task.Ticket
	var skipped []stopSkip
	var problems []string
	for _, ref := range refs {
		tk, err := resolveTicket(ctx, a, ref)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		if tk.Owner != who {
			skipped = append(skipped, stopSkip{Ticket: tk.ID, Reason: "not owned"})
			continue
		}
		targets = append(targets, tk)
	}
	return targets, skipped, problems, nil
}
