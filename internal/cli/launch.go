package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/quota"
	"acp/internal/scheduler"
	"acp/internal/task"
	"acp/internal/utils"
)

func cmdLaunch(ctx context.Context, args []string, io IO) (int, error) {
	o, code, err := parseLaunch(args, io)
	if err != nil {
		return code, err
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: o.preview})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	for i, ref := range o.brief.After {
		pre, err := resolveTicket(ctx, a, ref)
		if err != nil {
			return ExitError, err
		}
		o.brief.After[i] = pre.ID
	}
	if o.preview {
		return previewLaunch(ctx, a, io, o)
	}
	owner := constants.OPERATOR_OWNER
	if o.operator {
		err = dashboardOnly(ctx, io)
	} else {
		owner, err = orchestrator(ctx, a, io)
	}
	if err != nil {
		return ExitError, err
	}
	if o.every != 0 {
		return addSchedule(ctx, a, io, o.brief, owner, o.every, o.asJSON)
	}
	reviews := ""
	if o.review != "" {
		if owner, reviews, err = reviewTarget(ctx, a, &o, owner); err != nil {
			return ExitError, err
		}
	}
	return submitLaunch(ctx, a, io, o, owner, reviews)
}

func parseLaunch(args []string, io IO) (launchOptions, int, error) {
	var o launchOptions
	fs := newFlags("launch", io)
	fs.BoolVar(&o.preview, "preview", false, "show the route; write nothing")
	fs.StringVar(&o.file, "brief", "", "file holding the brief")
	fs.StringVar(&o.text, "text", "", "brief text")
	fs.StringVar(&o.paths, "paths", "", "comma-separated write scope (omit for unbounded)")
	fs.BoolVar(&o.readOnly, "read-only", false, "request no writes")
	fs.StringVar(&o.after, "after", "", "comma-separated prerequisite tickets (names)")
	fs.StringVar(&o.name, "name", "", "short task name")
	fs.StringVar(&o.cwd, "cwd", "", "working directory")
	fs.StringVar(&o.receipt, "receipt", "", "reuse a receipt to retry safely")
	fs.StringVar(&o.allow, "allow", "", "comma-separated providers the caller consents to")
	fs.BoolVar(&o.asJSON, "json", false, "JSON output")
	fs.BoolVar(&o.wait, "wait", false, "block until the ticket is reported or ends, then print the report")
	fs.DurationVar(&o.timeout, "timeout", constants.LAUNCH_WAIT_DEFAULT, "with --wait: give up after this long")
	fs.StringVar(&o.provider, "provider", "", "run on this provider, such as codex")
	fs.BoolVar(&o.operator, "operator", false, constants.OPERATOR_FLAG_HELP)
	fs.BoolVar(&o.worktree, "worktree", false, constants.WORKTREE_FLAG_HELP)
	fs.StringVar(&o.review, "review", "", constants.REVIEW_FLAG_HELP)
	fs.DurationVar(&o.every, "every", 0, constants.SCHEDULE_FLAG_HELP)
	fs.StringVar(&o.goal, "goal", "", "goal this ticket works towards; group by it on the dashboard")
	fs.Var(&o.scores, "score", "name=N:reason (repeatable)")
	if err := parse(fs, io, args); err != nil {
		return o, ExitUsage, err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return o, ExitUsage, usageError{"usage: acp launch [--preview | --wait [--timeout D]] ROLE[/KIND] [PRIORITY] --brief FILE|--text TEXT"}
	}
	timeoutSet := false
	fs.Visit(func(f *flag.Flag) { timeoutSet = timeoutSet || f.Name == "timeout" })
	if err := checkLaunchFlags(o, timeoutSet); err != nil {
		return o, ExitUsage, err
	}
	code, err := buildBrief(&o, fs.Arg(0), fs.Arg(1))
	return o, code, err
}

func checkLaunchFlags(o launchOptions, timeoutSet bool) error {
	switch {
	case o.every != 0 && (o.every < constants.SCHEDULE_MIN_EVERY || o.name == "" || o.wait || o.preview || o.worktree || o.review != "" || o.receipt != "" || o.after != ""):
		return usageError{constants.SCHEDULE_ERR_FLAGS}
	case o.every != 0 && !scheduleName.MatchString(o.name):
		return usageError{constants.SCHEDULE_ERR_NAME}
	case o.wait && o.preview:
		return usageError{"--wait and --preview are exclusive"}
	case o.review != "" && (o.worktree || o.preview || o.paths != "" || o.receipt != ""):
		return usageError{constants.REVIEW_ERR_FLAGS}
	case o.worktree && o.receipt != "":
		return usageError{constants.WORKTREE_ERR_RECEIPT}
	case timeoutSet && !o.wait:
		return usageError{"--timeout needs --wait"}
	case o.wait && o.timeout <= 0:
		return usageError{"--timeout must be positive"}
	}
	return nil
}

func buildBrief(o *launchOptions, roleArg, priorityArg string) (int, error) {
	role, kind, _ := strings.Cut(roleArg, "/")
	pri, err := task.ParsePriority(priorityArg)
	if err != nil {
		return ExitUsage, usageError{err.Error()}
	}
	body := o.text
	if o.file != "" {
		if o.text != "" {
			return ExitUsage, usageError{"--brief and --text are exclusive"}
		}
		b, err := os.ReadFile(o.file)
		if err != nil {
			return ExitError, err
		}
		body = string(b)
	}
	sc, err := parseScores(o.scores)
	if err != nil {
		return ExitUsage, err
	}
	dir, err := filepath.Abs(o.cwd)
	if err != nil {
		return ExitError, err
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	br := task.Brief{Provider: o.provider, Role: role, Kind: kind, Name: o.name, Priority: pri, CWD: dir, Text: body, Scores: sc, Goal: strings.TrimSpace(utils.Safe(o.goal))}
	switch {
	case o.readOnly && o.paths != "":
		return ExitUsage, usageError{"--read-only and --paths are exclusive"}
	case o.readOnly:
		br.Scope = task.Scope{Paths: []string{}}
	case o.paths != "":
		br.Scope = task.Scope{Paths: splitList(o.paths)}
	}
	br.After = splitList(o.after)
	o.opted = map[string]bool{}
	for _, p := range splitList(o.allow) {
		o.opted[p] = true
	}
	o.brief = br
	return ExitOK, nil
}

func previewLaunch(ctx context.Context, a *app.App, io IO, o launchOptions) (int, error) {
	ex, err := a.Sched.Preview(ctx, o.brief, o.opted)
	if err != nil {
		return ExitError, err
	}
	if o.asJSON {
		printJSON(io, ex)
	} else {
		fmt.Fprint(io.Out, ex.String())
	}
	return ExitOK, nil
}

func reviewTarget(ctx context.Context, a *app.App, o *launchOptions, owner string) (string, string, error) {
	target, err := resolveTicket(ctx, a, o.review)
	if err != nil {
		return "", "", err
	}
	if o.operator {
		owner = target.Owner
	} else if owner != target.Owner {
		return "", "", scheduler.ErrNotOwner
	}
	if err := reviewBrief(ctx, a, &o.brief, target); err != nil {
		return "", "", err
	}
	return owner, target.ID, nil
}

func submitLaunch(ctx context.Context, a *app.App, io IO, o launchOptions, owner, reviews string) (int, error) {
	quota.Refresh(ctx, a.Store, a.Paths.State, a.Rules.Providers, io.Getenv, false)
	if err := a.Sched.Reconcile(ctx); err != nil {
		return ExitError, err
	}
	if err := warnNearLimit(ctx, a, io, o.brief); err != nil {
		return ExitError, err
	}
	drop := func() {}
	if o.worktree {
		var err error
		if drop, err = addWorktree(ctx, a.Paths.State, &o.brief, io); err != nil {
			return ExitError, err
		}
	}
	tk, created, err := a.Sched.Submit(ctx, scheduler.SubmitRequest{Brief: o.brief, Owner: owner, Receipt: o.receipt, Reviews: reviews})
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
	if o.wait {
		return launchWait(ctx, a, io, cur, o.timeout, o.asJSON)
	}
	if !o.asJSON {
		powerHint(io, a.Rules.KeepAwake)
	}
	rec := map[string]any{"ticket": cur.ID, "state": cur.State, "reason": cur.Reason, "receipt": cur.Receipt, "created": created, "provider": cur.Provider, "profile": cur.Profile}
	if o.asJSON {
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
