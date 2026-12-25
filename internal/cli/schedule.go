package cli

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/scheduler"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/utils"
)

func cmdSchedule(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("schedule", io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	sub := fs.Arg(0)
	removing := sub == "remove" && fs.NArg() == 2
	if !removing && !(fs.NArg() == 0 || sub == "list" && fs.NArg() == 1) {
		return ExitUsage, usageError{constants.SCHEDULE_USAGE}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: !removing})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if removing {
		return removeSchedule(ctx, a, io, fs.Arg(1), *operator)
	}
	var all []store.Schedule
	if a.Store != nil {
		if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { all, err = tx.Schedules(); return }); err != nil {
			return ExitError, err
		}
	}
	rows := []map[string]any{}
	for _, s := range all {
		rows = append(rows, map[string]any{"name": s.Name, "role": s.Brief.Role, "every": s.Every.String(), "next": s.Next.UTC().Format(time.RFC3339), "last": s.Last, "cwd": s.Brief.CWD, "error": s.Error})
	}
	if *asJSON {
		printJSON(io, rows)
		return ExitOK, nil
	}
	for _, s := range all {
		fmt.Fprintf(io.Out, "%-20s %-14s every %-8s next %s\n", utils.Safe(s.Name), utils.Safe(s.Brief.Role), s.Every, s.Next.Format(time.RFC3339))
		if s.Error != "" {
			fmt.Fprintf(io.Out, "  failed: %s\n", utils.Safe(s.Error))
		}
	}
	return ExitOK, nil
}

func removeSchedule(ctx context.Context, a *app.App, io IO, name string, operator bool) (int, error) {
	var who string
	var err error
	switch {
	case operator && fromActionDashboard(io):
		err = refuseManagedWorker(ctx, io)
	case operator:
		err = refuseNonOperator(ctx, io)
	default:
		who, err = orchestrator(ctx, a, io)
	}
	if err != nil {
		return ExitError, err
	}
	err = a.Store.Tx(ctx, func(tx *store.Tx) error {
		all, err := tx.Schedules()
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(all, func(s store.Schedule) bool { return s.Name == name }); i >= 0 && !operator && all[i].Owner != who {
			return scheduler.ErrNotOwner
		}
		return tx.DeleteSchedule(name)
	})
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "removed schedule %s\n", utils.Safe(name))
	return ExitOK, nil
}

func addSchedule(ctx context.Context, a *app.App, io IO, br task.Brief, owner string, every time.Duration, asJSON bool) (int, error) {
	if _, err := a.Sched.Preview(ctx, br, nil); err != nil {
		return ExitError, err
	}
	next := time.Now().Add(every)
	err := a.Store.Tx(ctx, func(tx *store.Tx) error {
		all, err := tx.Schedules()
		if err != nil {
			return err
		}
		if slices.ContainsFunc(all, func(s store.Schedule) bool { return s.Name == br.Name }) {
			return fmt.Errorf("schedule %s exists; remove it first", br.Name)
		}
		return tx.PutSchedule(store.Schedule{Name: br.Name, Owner: owner, Every: every, Next: next, Brief: br})
	})
	if err != nil {
		return ExitError, err
	}
	if asJSON {
		printJSON(io, map[string]any{"schedule": br.Name, "every": every.String(), "next": next.UTC().Format(time.RFC3339)})
	} else {
		fmt.Fprintf(io.Out, "scheduled %s every %s, first run %s\n", utils.Safe(br.Name), every, next.Format(time.RFC3339))
	}
	return ExitOK, nil
}

var scheduleName = regexp.MustCompile(constants.DASHBOARD_WORD_PATTERN)
