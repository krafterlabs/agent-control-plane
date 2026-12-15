package cli

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"time"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/tui"
)

func cmdQuota(ctx context.Context, args []string, io IO) (int, error) {
	if len(args) == 0 || (args[0] != "record" && args[0] != "status") {
		return ExitUsage, usageError{"usage: acp quota record PROVIDER PERCENT [--pool NAME] [--ttl 24h] | acp quota status [--json]"}
	}
	fs := newFlags("quota", io)
	pool := fs.String("pool", "default", "quota pool (weekly, monthly, ...)")
	ttl := fs.Duration("ttl", 24*time.Hour, "how long the reading is trusted")
	resets := fs.String("resets", "", "YYYY-MM-DD the quota resets; the reading is trusted until the end of that day")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args[1:]); err != nil {
		return ExitUsage, err
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: args[0] == "status"})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if args[0] == "record" {
		if fs.NArg() != 2 {
			return ExitUsage, usageError{"usage: acp quota record PROVIDER PERCENT"}
		}
		prov := fs.Arg(0)
		if _, ok := a.Rules.Providers[prov]; !ok {
			return ExitError, fmt.Errorf("unknown provider %q (see ruleset providers)", prov)
		}
		pct, err := strconv.Atoi(fs.Arg(1))
		if err != nil || pct < 0 || pct > 100 {
			return ExitUsage, usageError{"PERCENT must be a whole number from 0 to 100"}
		}
		if *resets != "" && flagSet(fs, "ttl") {
			return ExitUsage, usageError{"use either --ttl or --resets, not both"}
		}
		if *ttl <= 0 {
			return ExitUsage, usageError{"--ttl must be positive"}
		}
		now := time.Now()
		expires := now.Add(*ttl)
		if *resets != "" {
			day, err := time.ParseInLocation("2006-01-02", *resets, time.Local)
			if err != nil {
				return ExitUsage, usageError{"--resets must look like 2026-12-31"}
			}
			expires = day.AddDate(0, 0, 1)
			if !expires.After(now) {
				return ExitUsage, usageError{"--resets is in the past"}
			}
		}
		if err := a.Store.Tx(ctx, func(tx *store.Tx) error { return tx.PutQuota(prov, *pool, pct, now, expires) }); err != nil {
			return ExitError, err
		}
		fmt.Fprintf(io.Out, "recorded %s %s %d%% (expires %s)\n", prov, *pool, pct, expires.Format(time.RFC3339))
		return ExitOK, nil
	}
	var rows []store.QuotaRow
	if a.Store != nil {
		if err := a.Store.View(ctx, func(tx *store.Tx) (e error) { rows, e = tx.Quotas(time.Now()); return }); err != nil {
			return ExitError, err
		}
	}
	if *asJSON {
		out := []map[string]any{}
		for _, r := range rows {
			out = append(out, map[string]any{"provider": r.Provider, "pool": r.Pool, "percent": r.Percent, "recorded_at": r.RecordedAt, "expires_at": r.ExpiresAt})
		}
		printJSON(io, out)
		return ExitOK, nil
	}
	if len(rows) == 0 {
		fmt.Fprintln(io.Out, "no current readings: every provider's quota is Unknown")
	}
	th := io.theme()
	for _, r := range rows {
		pct := th.Paint(tui.Severity(r.Percent, a.Rules.Providers[r.Provider].QuotaCeilingPct), fmt.Sprintf("%3d%%", r.Percent))
		fmt.Fprintf(io.Out, "%-10s %-8s %s  recorded %s ago\n", r.Provider, r.Pool, pct, time.Since(r.RecordedAt).Round(time.Second))
	}
	return ExitOK, nil
}

func cmdRework(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("rework", io)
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
	who, err := orchestrator(ctx, a, io)
	if err != nil {
		return ExitError, err
	}
	if err := a.Sched.Rework(ctx, id, who); err != nil {
		return ExitError, err
	}
	if _, err := a.Sched.Tick(ctx); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "reworking %s; dependents were invalidated\n", id)
	return ExitOK, nil
}

func flagSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
