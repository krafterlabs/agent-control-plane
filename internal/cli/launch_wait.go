package cli

import (
	"context"
	"fmt"
	"time"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/utils"
)

func launchWait(ctx context.Context, a *app.App, io IO, start task.Ticket, timeout time.Duration, asJSON bool) (int, error) {
	if !asJSON {
		fmt.Fprintf(io.Out, "ticket %s %s receipt %s; waiting up to %s\n", start.ID, start.State, start.Receipt, timeout)
	}
	deadline := time.Now().Add(timeout)
	cur := start
	for !waitOver(cur.State) && time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ExitError, ctx.Err()
		case <-time.After(min(launchWaitPoll, max(time.Until(deadline), 0))):
		}
		if err := a.Sched.Reconcile(ctx); err != nil {
			return ExitError, err
		}
		if _, err := a.Sched.Tick(ctx); err != nil {
			return ExitError, err
		}
		if _, err := a.Sched.Deliver(ctx); err != nil {
			return ExitError, err
		}
		next, err := getTicket(ctx, a, start.ID)
		if err != nil {
			return ExitError, err
		}
		cur = next
	}
	evidence := ""
	if cur.State == task.Reported || cur.State == task.Closed {
		ev, err := lastReport(ctx, a, cur.ID)
		if err != nil {
			return ExitError, err
		}
		evidence = ev
	}
	timedOut := !waitOver(cur.State)
	if asJSON {
		printJSON(io, map[string]any{"ticket": cur.ID, "state": cur.State, "reason": cur.Reason, "evidence": evidence, "timed_out": timedOut})
	} else {
		fmt.Fprintf(io.Out, "ticket %s %s\n", cur.ID, cur.State)
		if cur.Reason != "" {
			fmt.Fprintf(io.Out, "reason: %s\n", utils.Safe(cur.Reason))
		}
		if evidence != "" {
			fmt.Fprintf(io.Out, "report: %s\n", utils.Safe(evidence))
		}
		if cur.State == task.Reported {
			fmt.Fprintf(io.Out, "next: acp close %s (or --failed --reason TEXT)\n", cur.ID)
		}
	}
	switch {
	case timedOut && cur.State == task.Queued:
		return ExitQueued, fmt.Errorf("timed out after %s; ticket %s is still queued", timeout, cur.ID)
	case timedOut:
		return ExitError, fmt.Errorf("timed out after %s; ticket %s is %s (it keeps running; check it with acp status %s)", timeout, cur.ID, cur.State, cur.ID)
	case cur.State == task.Reported || cur.State == task.Closed:
		return ExitOK, nil
	}
	return ExitError, fmt.Errorf("ticket %s ended %s", cur.ID, cur.State)
}

func waitOver(s task.State) bool {
	switch s {
	case task.Reported, task.Closed, task.Failed, task.Dropped, task.Blocked, task.Stale:
		return true
	}
	return false
}

func lastReport(ctx context.Context, a *app.App, id string) (string, error) {
	var evs []store.Event
	if err := a.Store.View(ctx, func(tx *store.Tx) (err error) { evs, err = tx.Events(id); return }); err != nil {
		return "", err
	}
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Kind == "report" {
			return evs[i].Detail, nil
		}
	}
	return "", nil
}
