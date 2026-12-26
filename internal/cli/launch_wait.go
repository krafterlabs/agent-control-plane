package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
	"acp/internal/utils"
)

func launchWait(ctx context.Context, a *app.App, io IO, start task.Ticket, timeout time.Duration, asJSON bool) (int, error) {
	if !asJSON {
		fmt.Fprintf(io.Out, "ticket %s %s receipt %s; waiting up to %s\n", start.Label(), start.State, start.Receipt, timeout)
	}
	began := time.Now()
	deadline := began.Add(timeout)
	cur := start
	blocked, streak := false, 0
	for !waitOver(cur.State) && !blocked && time.Now().Before(deadline) {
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
		if !waitOver(cur.State) {
			acts, err := collectActivity(ctx, a, []task.Ticket{cur})
			if err != nil {
				return ExitError, err
			}
			act := acts[cur.ID]
			if act.State == constants.ACTIVITY_WAITING_INPUT {
				streak++
			} else {
				streak = 0
			}
			blocked = blockedOnInput(act, began, streak)
		}
	}
	screen := ""
	if blocked {
		screen = workerScreen(ctx, a, cur.ID)
	}
	evidence := ""
	if cur.State == task.Reported || cur.State == task.Closed {
		ev, err := lastReport(ctx, a, cur.ID)
		if err != nil {
			return ExitError, err
		}
		evidence = ev
	}
	timedOut := !waitOver(cur.State) && !blocked
	if asJSON {
		out := map[string]any{"ticket": cur.ID, "state": cur.State, "reason": cur.Reason, "evidence": evidence, "timed_out": timedOut}
		if blocked {
			out["waiting_input"], out["screen"] = true, screen
		}
		printJSON(io, out)
	} else {
		if screen != "" {
			fmt.Fprintf(io.Out, "the worker's screen:\n%s\n", screen)
		}
		fmt.Fprintf(io.Out, "ticket %s %s\n", cur.Label(), cur.State)
		if cur.Reason != "" {
			fmt.Fprintf(io.Out, "reason: %s\n", utils.Safe(cur.Reason))
		}
		if evidence != "" {
			fmt.Fprintf(io.Out, "report: %s\n", utils.Safe(evidence))
		}
		if cur.State == task.Reported {
			fmt.Fprintf(io.Out, "next: acp close %s (or --failed --reason TEXT)\n", cur.Label())
		}
	}
	switch {
	case blocked:
		return ExitError, fmt.Errorf("ticket %s is waiting for input; it keeps running. Answer it in the worker's terminal and wait again with the same command plus --receipt %s, or end it with acp close %s --failed --reason TEXT", cur.Label(), start.Receipt, cur.Label())
	case timedOut && cur.State == task.Queued:
		return ExitQueued, fmt.Errorf("timed out after %s; ticket %s is still queued", timeout, cur.Label())
	case timedOut:
		return ExitError, fmt.Errorf("timed out after %s; ticket %s is %s (it keeps running; check it with acp status %s)", timeout, cur.Label(), cur.State, cur.Label())
	case cur.State == task.Reported || cur.State == task.Closed:
		return ExitOK, nil
	}
	return ExitError, fmt.Errorf("ticket %s ended %s", cur.Label(), cur.State)
}

func blockedOnInput(act types.Activity, began time.Time, streak int) bool {
	if act.State != constants.ACTIVITY_WAITING_INPUT {
		return false
	}
	if act.Heuristic {
		return streak >= constants.LAUNCH_WAIT_GUESS_POLLS
	}
	return !act.Since.Before(began.Truncate(time.Second))
}

func workerScreen(ctx context.Context, a *app.App, id string) string {
	text, err := a.Sess.Read(ctx, task.SessionID(id), constants.ACTIVITY_PANE_LINES)
	if err != nil {
		return ""
	}
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimRight(utils.Safe(l), " "); l != "" {
			out = append(out, "  "+l)
		}
	}
	return strings.Join(out[max(len(out)-constants.LAUNCH_WAIT_SCREEN_LINES, 0):], "\n")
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
		if evs[i].Kind == constants.EVENT_REPORT {
			return evs[i].Detail, nil
		}
	}
	return "", nil
}
