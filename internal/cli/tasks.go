package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/quota"
	"acp/internal/scheduler"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/utils"
)

func (s *scoreFlags) String() string { return strings.Join(*s, ",") }

func (s *scoreFlags) Set(v string) error { *s = append(*s, v); return nil }

func parseScores(in []string) (task.Scores, error) {
	sc := task.Scores{Reasons: map[string]string{}}
	for _, e := range in {
		kv, reason, _ := strings.Cut(e, ":")
		name, val, ok := strings.Cut(kv, "=")
		n, err := strconv.Atoi(val)
		if !ok || err != nil {
			return sc, usageError{fmt.Sprintf("bad --score %q (want name=N:reason)", e)}
		}
		switch name {
		case "scope":
			sc.Scope = n
		case "uncertainty":
			sc.Uncertainty = n
		case "impact":
			sc.Impact = n
		case "coordination":
			sc.Coordination = n
		default:
			return sc, usageError{fmt.Sprintf("unknown score %q", name)}
		}
		sc.Reasons[name] = reason
	}
	return sc, nil
}

func cmdLaunch(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("launch", io)
	preview := fs.Bool("preview", false, "show the route; write nothing")
	brief := fs.String("brief", "", "file holding the brief")
	text := fs.String("text", "", "brief text")
	paths := fs.String("paths", "", "comma-separated write scope (omit for unbounded)")
	readOnly := fs.Bool("read-only", false, "request no writes")
	after := fs.String("after", "", "comma-separated prerequisite tickets (names)")
	name := fs.String("name", "", "short task name")
	cwd := fs.String("cwd", "", "working directory")
	receipt := fs.String("receipt", "", "reuse a receipt to retry safely")
	optIn := fs.String("allow", "", "comma-separated providers the caller consents to")
	asJSON := fs.Bool("json", false, "JSON output")
	wait := fs.Bool("wait", false, "block until the ticket is reported or ends, then print the report")
	timeout := fs.Duration("timeout", constants.LAUNCH_WAIT_DEFAULT, "with --wait: give up after this long")
	only := fs.String("provider", "", "run on this provider, such as codex")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	worktree := fs.Bool("worktree", false, constants.WORKTREE_FLAG_HELP)
	review := fs.String("review", "", constants.REVIEW_FLAG_HELP)
	every := fs.Duration("every", 0, constants.SCHEDULE_FLAG_HELP)
	goal := fs.String("goal", "", "goal this ticket works towards; group by it on the dashboard")
	var scores scoreFlags
	fs.Var(&scores, "score", "name=N:reason (repeatable)")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return ExitUsage, usageError{"usage: acp launch [--preview | --wait [--timeout D]] ROLE[/KIND] [PRIORITY] --brief FILE|--text TEXT"}
	}
	timeoutSet := false
	fs.Visit(func(f *flag.Flag) { timeoutSet = timeoutSet || f.Name == "timeout" })
	switch {
	case *every != 0 && (*every < constants.SCHEDULE_MIN_EVERY || *name == "" || *wait || *preview || *worktree || *review != "" || *receipt != "" || *after != ""):
		return ExitUsage, usageError{constants.SCHEDULE_ERR_FLAGS}
	case *every != 0 && !scheduleName.MatchString(*name):
		return ExitUsage, usageError{constants.SCHEDULE_ERR_NAME}
	case *wait && *preview:
		return ExitUsage, usageError{"--wait and --preview are exclusive"}
	case *review != "" && (*worktree || *preview || *paths != "" || *receipt != ""):
		return ExitUsage, usageError{constants.REVIEW_ERR_FLAGS}
	case *worktree && *receipt != "":
		return ExitUsage, usageError{constants.WORKTREE_ERR_RECEIPT}
	case timeoutSet && !*wait:
		return ExitUsage, usageError{"--timeout needs --wait"}
	case *wait && *timeout <= 0:
		return ExitUsage, usageError{"--timeout must be positive"}
	}
	role, kind, _ := strings.Cut(fs.Arg(0), "/")
	pri, err := task.ParsePriority(fs.Arg(1))
	if err != nil {
		return ExitUsage, usageError{err.Error()}
	}
	body := *text
	if *brief != "" {
		if *text != "" {
			return ExitUsage, usageError{"--brief and --text are exclusive"}
		}
		b, err := os.ReadFile(*brief)
		if err != nil {
			return ExitError, err
		}
		body = string(b)
	}
	sc, err := parseScores(scores)
	if err != nil {
		return ExitUsage, err
	}
	dir, err := filepath.Abs(*cwd)
	if err != nil {
		return ExitError, err
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	br := task.Brief{Provider: *only, Role: role, Kind: kind, Name: *name, Priority: pri, CWD: dir, Text: body, Scores: sc, Goal: strings.TrimSpace(utils.Safe(*goal))}
	switch {
	case *readOnly && *paths != "":
		return ExitUsage, usageError{"--read-only and --paths are exclusive"}
	case *readOnly:
		br.Scope = task.Scope{Paths: []string{}}
	case *paths != "":
		br.Scope = task.Scope{Paths: splitList(*paths)}
	}
	br.After = splitList(*after)
	opted := map[string]bool{}
	for _, p := range splitList(*optIn) {
		opted[p] = true
	}

	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: *preview})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	for i, ref := range br.After {
		pre, err := resolveTicket(ctx, a, ref)
		if err != nil {
			return ExitError, err
		}
		br.After[i] = pre.ID
	}

	if *preview {
		ex, err := a.Sched.Preview(ctx, br, opted)
		if err != nil {
			return ExitError, err
		}
		if *asJSON {
			printJSON(io, ex)
		} else {
			fmt.Fprint(io.Out, ex.String())
		}
		return ExitOK, nil
	}

	owner := constants.OPERATOR_OWNER
	if *operator {
		err = dashboardOnly(ctx, io)
	} else {
		owner, err = orchestrator(ctx, a, io)
	}
	if err != nil {
		return ExitError, err
	}

	if *every != 0 {
		return addSchedule(ctx, a, io, br, owner, *every, *asJSON)
	}

	reviews := ""
	if *review != "" {
		target, err := resolveTicket(ctx, a, *review)
		if err != nil {
			return ExitError, err
		}
		if *operator {
			owner = target.Owner
		} else if owner != target.Owner {
			return ExitError, scheduler.ErrNotOwner
		}
		if err := reviewBrief(ctx, a, &br, target); err != nil {
			return ExitError, err
		}
		reviews = target.ID
	}

	quota.Refresh(ctx, a.Store, a.Paths.State, a.Rules.Providers, io.Getenv, false)
	if err := a.Sched.Reconcile(ctx); err != nil {
		return ExitError, err
	}
	if err := warnNearLimit(ctx, a, io, br); err != nil {
		return ExitError, err
	}
	drop := func() {}
	if *worktree {
		if drop, err = addWorktree(ctx, a.Paths.State, &br, io); err != nil {
			return ExitError, err
		}
	}
	tk, created, err := a.Sched.Submit(ctx, scheduler.SubmitRequest{Brief: br, Owner: owner, Receipt: *receipt, Reviews: reviews})
	if err != nil {
		drop()
		return ExitError, err
	}
	if _, err := a.Sched.Tick(ctx); err != nil {
		return ExitError, err
	}
	cur, err := getTicket(ctx, a, tk.ID)
	if err != nil {
		return ExitError, err
	}
	if *wait {
		return launchWait(ctx, a, io, cur, *timeout, *asJSON)
	}
	if !*asJSON {
		powerHint(io, a.Rules.KeepAwake)
	}
	rec := map[string]any{"ticket": cur.ID, "state": cur.State, "reason": cur.Reason, "receipt": cur.Receipt, "created": created, "provider": cur.Provider, "profile": cur.Profile}
	if *asJSON {
		printJSON(io, rec)
	} else {
		fmt.Fprintf(io.Out, "ticket %s %s receipt %s\n", cur.Label(), cur.State, cur.Receipt)
		if cur.Reason != "" {
			fmt.Fprintf(io.Out, "reason: %s\n", utils.Safe(cur.Reason))
		}
	}
	if cur.State == task.Queued {
		return ExitQueued, nil
	}
	return ExitOK, nil
}

func warnNearLimit(ctx context.Context, a *app.App, io IO, br task.Brief) error {
	if br.Provider == "" {
		return nil
	}
	ex, err := a.Sched.Preview(ctx, br, nil)
	if err != nil {
		return err
	}
	for _, c := range ex.Candidates {
		if c.Warning != "" {
			fmt.Fprintf(io.Err, "warning: %s\n", c.Warning)
			return nil
		}
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getTicket(ctx context.Context, a *app.App, id string) (tk task.Ticket, err error) {
	err = a.Store.View(ctx, func(tx *store.Tx) (e error) { tk, e = tx.Get(id); return })
	return
}

func ticketRow(t task.Ticket) map[string]any {
	scope := any(t.Brief.Scope.Paths)
	switch {
	case t.Brief.Scope.Unbounded():
		scope = "unbounded"
	case t.Brief.Scope.ReadOnly():
		scope = "read-only"
	}
	deps := []string{}
	for _, d := range t.Deps {
		deps = append(deps, d.On)
	}
	row := map[string]any{"id": t.ID, "state": t.State, "reason": t.Reason, "role": t.Brief.Role, "name": t.Brief.Name,
		"provider": t.Provider, "profile": t.Profile, "owner": t.Owner, "attempt": t.Attempt,
		"generation": t.Generation, "deps": deps, "scope": scope}
	if t.Brief.Goal != "" {
		row["goal"] = t.Brief.Goal
	}
	if t.Held && t.State == task.Queued {
		row["held"] = true
	}
	if t.ReservedAt > 0 && t.State != task.Queued {
		row["started_at"] = time.UnixMilli(t.ReservedAt).UTC().Format(time.RFC3339)
	}
	if t.State.Terminal() && t.ClosedAt > 0 {
		row["ended_at"] = time.UnixMilli(t.ClosedAt).UTC().Format(time.RFC3339)
	}
	return row
}

func cmdStatus(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("status", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 1 {
		return ExitUsage, usageError{"usage: acp status [TICKET] [--json]"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var ts []task.Ticket
	if a.Store != nil {
		err = a.Store.View(ctx, func(tx *store.Tx) (e error) { ts, e = tx.List(); return })
		if err != nil {
			return ExitError, err
		}
	}
	if fs.NArg() == 1 {
		wantT, err := matchTicket(fs.Arg(0), ts)
		if err != nil {
			return ExitError, err
		}
		for _, t := range ts {
			if t.ID == wantT.ID {
				if *asJSON {
					printJSON(io, addCost(ticketRow(t), ticketCosts(a, io.Getenv, []task.Ticket{t})[t.ID]))
				} else {
					fmt.Fprintf(io.Out, "%s %s %s\n", t.Label(), t.State, utils.Safe(t.Reason))
					fmt.Fprintf(io.Out, "cost: %s\n", costWord(ticketCosts(a, io.Getenv, []task.Ticket{t})[t.ID]))
					printActivity(ctx, a, io, t)
				}
				if t.State == task.Queued {
					return ExitQueued, nil
				}
				return ExitOK, nil
			}
		}
		return ExitError, fmt.Errorf("no ticket %q", fs.Arg(0))
	}
	costs := ticketCosts(a, io.Getenv, ts)
	rows := []map[string]any{}
	for _, t := range ts {
		rows = append(rows, addCost(ticketRow(t), costs[t.ID]))
	}
	if *asJSON {
		printJSON(io, rows)
		return ExitOK, nil
	}
	if len(ts) == 0 {
		fmt.Fprintln(io.Out, "no tickets")
	}
	th := io.theme()
	width := 0
	for _, t := range ts {
		width = max(width, len([]rune(utils.Safe(t.Label()))))
	}
	for _, t := range ts {
		fmt.Fprintf(io.Out, "%-*s %s %-9s %-12s %-10s %s\n", width, utils.Safe(t.Label()), stateWord(th, string(t.State), 5), t.State, utils.Safe(t.Brief.Role), costWord(costs[t.ID]), utils.Safe(t.Reason))
	}
	return ExitOK, nil
}

func printActivity(ctx context.Context, a *app.App, io IO, t task.Ticket) {
	acts, err := collectActivity(ctx, a, []task.Ticket{t})
	act := acts[t.ID]
	if err != nil || act.State == "" || act.State == constants.ACTIVITY_UNKNOWN {
		return
	}
	note := ""
	if act.Heuristic {
		note = " (a guess from its screen)"
	}
	fmt.Fprintf(io.Out, "activity: %s%s\n", act.State, note)
	if act.State != constants.ACTIVITY_WAITING_INPUT || io.Getenv(constants.ENV_ACP_TICKET) != "" {
		return
	}
	if screen := workerScreen(ctx, a, t.ID); screen != "" {
		fmt.Fprintf(io.Out, "the worker's screen:\n%s\n", screen)
	}
}

func ticketArg(fs interface {
	Arg(int) string
	NArg() int
}, io IO) (string, error) {
	if fs.NArg() == 1 {
		return fs.Arg(0), nil
	}
	if t := io.Getenv(constants.ENV_ACP_TICKET); t != "" && fs.NArg() == 0 {
		return t, nil
	}
	return "", usageError{"a TICKET argument is required"}
}

func cmdReport(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("report", io)
	ev := fs.String("evidence", "", "what was done and how it was verified")
	asJSON := fs.Bool("json", false, "JSON output")
	verdict := fs.String("verdict", "", constants.VERDICT_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	id, err := ticketArg(fs, io)
	if err != nil {
		return ExitUsage, err
	}
	if strings.TrimSpace(*ev) == "" {
		return ExitUsage, usageError{"--evidence is required"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	who, err := caller(ctx, a, io)
	if err != nil {
		return ExitError, err
	}
	tk, err := resolveTicket(ctx, a, id)
	if err != nil {
		return ExitError, err
	}
	id = tk.ID
	if err := a.Sched.Report(ctx, id, who, *ev, *verdict); err != nil {
		return ExitError, err
	}
	if *asJSON {
		cur, err := getTicket(ctx, a, id)
		if err != nil {
			return ExitError, err
		}
		printJSON(io, map[string]any{"ticket": id, "action": "report", "state": string(cur.State)})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "reported %s\n", tk.Label())
	return ExitOK, nil
}

func cmdClose(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("close", io)
	failed := fs.Bool("failed", false, "close as failed")
	dropped := fs.Bool("dropped", false, "close as dropped")
	reason := fs.String("reason", "", "required for failed/dropped")
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, "fail or drop a ticket you do not own, from your terminal or acp dashboard --actions")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	id, err := ticketArg(fs, io)
	if err != nil {
		return ExitUsage, err
	}
	d := task.Accepted
	switch {
	case *failed && *dropped:
		return ExitUsage, usageError{"--failed and --dropped are exclusive"}
	case *failed:
		d = task.FailedD
	case *dropped:
		d = task.DroppedD
	}
	page := *operator && fromActionDashboard(io)
	switch {
	case page:
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
	case *operator:
		if d == task.Accepted {
			return ExitUsage, usageError{"--operator needs --failed or --dropped: only the owner or acp dashboard --actions accepts work"}
		}
		if err := refuseNonOperator(ctx, io); err != nil {
			return ExitError, err
		}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var who string
	if !*operator {
		if who, err = orchestrator(ctx, a, io); err != nil {
			return ExitError, err
		}
	}
	tk, err := resolveTicket(ctx, a, id)
	if err != nil {
		return ExitError, err
	}
	id = tk.ID
	closeTicket := func() error { return a.Sched.Close(ctx, id, who, d, *reason) }
	switch {
	case page && d == task.Accepted:
		closeTicket = func() error {
			if err := a.Sched.Close(ctx, id, tk.Owner, d, *reason); err != nil {
				return err
			}
			return operatorEvent(ctx, a, id, "accept")
		}
	case *operator:
		closeTicket = func() error { return a.Sched.OperatorClose(ctx, id, tk.Attempt, d, *reason) }
	}
	if err := closeTicket(); err != nil {
		return ExitError, err
	}

	if _, err := a.Sched.Tick(ctx); err != nil {
		return ExitError, err
	}
	if *asJSON {
		cur, err := getTicket(ctx, a, id)
		if err != nil {
			return ExitError, err
		}
		printJSON(io, map[string]any{"ticket": id, "action": "close", "state": string(cur.State)})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "closed %s as %s\n", tk.Label(), d)
	return ExitOK, nil
}
