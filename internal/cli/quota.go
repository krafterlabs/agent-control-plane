package cli

import (
	"context"
	"fmt"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
)

func cmdQuota(ctx context.Context, args []string, io IO) (int, error) {
	rest := args
	if len(args) > 0 && args[0] == "status" {
		rest = args[1:]
	}
	fs := newFlags("quota", io)
	asJSON := fs.Bool("json", false, "JSON output")
	force := fs.Bool("refresh", false, "read every provider now, even if it was read in the last 10 minutes")
	if err := parse(fs, io, rest); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp quota [status] [--json] [--refresh]"}
	}
	return quotaStatus(ctx, io, *asJSON, *force)
}

func quotaStatus(ctx context.Context, io IO, asJSON, force bool) (int, error) {
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	refreshQuota(ctx, a, io.Getenv, force)
	rows, err := quotaRows(ctx, a)
	if err != nil {
		return ExitError, err
	}
	if asJSON {
		printJSON(io, quotaJSON(a, rows))
		return ExitOK, nil
	}
	if len(rows) == 0 {
		fmt.Fprintln(io.Out, "no readings yet. They are read from Claude Code, Codex and agy by themselves once one of them is installed and signed in.")
	}
	th := io.theme()
	for _, r := range rows {
		pct := paint(th, severity(r.Percent, a.Rules.Providers[r.Provider].QuotaCeilingPct), fmt.Sprintf("%3d%%", r.Percent))
		fmt.Fprintf(io.Out, "%-10s %-13s %s  resets %s  as of %s ago\n", r.Provider, constants.QUOTA_POOL_LABELS[r.Pool], pct, r.ExpiresAt.Local().Format("Mon 15:04"), time.Since(r.RecordedAt).Round(time.Second))
	}
	return ExitOK, nil
}

func cmdRework(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("rework", io)
	asJSON := fs.Bool("json", false, "JSON output")
	operator := fs.Bool("operator", false, constants.OPERATOR_FLAG_HELP)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	id, err := ticketArg(fs, io)
	if err != nil {
		return ExitUsage, err
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var who string
	if *operator {
		err = dashboardOnly(ctx, io)
	} else {
		who, err = orchestrator(ctx, a, io)
	}
	if err != nil {
		return ExitError, err
	}
	tk, err := resolveTicket(ctx, a, id)
	if err != nil {
		return ExitError, err
	}
	id = tk.ID
	if *operator {
		who = tk.Owner
	}
	if err := a.Sched.Rework(ctx, id, who); err != nil {
		return ExitError, err
	}
	if *operator {
		if err := operatorEvent(ctx, a, id, "rework"); err != nil {
			return ExitError, err
		}
	}
	if _, err := a.Sched.Tick(ctx); err != nil {
		return ExitError, err
	}
	if *asJSON {
		cur, err := getTicket(ctx, a, id)
		if err != nil {
			return ExitError, err
		}
		printJSON(io, map[string]any{"ticket": id, "action": "rework", "state": string(cur.State)})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "reworking %s; dependents were invalidated\n", tk.Label())
	return ExitOK, nil
}

func quotaRows(ctx context.Context, a *app.App) (rows []store.QuotaRow, err error) {
	if a.Store == nil {
		return nil, nil
	}
	err = a.Store.View(ctx, func(tx *store.Tx) (e error) { rows, e = tx.Quotas(time.Now()); return })
	return rows, err
}

func quotaJSON(a *app.App, rows []store.QuotaRow) []map[string]any {
	out := []map[string]any{}
	for _, r := range rows {
		row := map[string]any{"provider": r.Provider, "pool": r.Pool, "percent": r.Percent, "recorded_at": r.RecordedAt, "expires_at": r.ExpiresAt}
		if c := a.Rules.Providers[r.Provider].QuotaCeilingPct; c > 0 {
			row["ceiling_pct"] = c
		}
		out = append(out, row)
	}
	return out
}
