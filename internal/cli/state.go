package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"time"

	"acp/internal/app"
	"acp/internal/install"
	"acp/internal/monitor"
	"acp/internal/provider"
	"acp/internal/store"
	"acp/internal/task"
)

func cmdState(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("state", io)
	asJSON := fs.Bool("json", false, "JSON output (required)")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if !*asJSON {
		return ExitUsage, usageError{"only --json is supported"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	tickets, sessions := []map[string]any{}, []map[string]any{}
	var native []store.NativeEvent
	degraded := ""
	if a.Store != nil {
		err = a.Store.View(ctx, func(tx *store.Tx) error {
			ts, err := tx.List()
			if err != nil {
				return err
			}
			for _, t := range ts {
				tickets = append(tickets, ticketRow(t))
			}
			native, err = tx.NativeEvents()
			return err
		})
		if err != nil {
			return ExitError, err
		}
	}
	obs, err := a.Host.Inventory(ctx)
	if err != nil {
		degraded = "terminal inventory unavailable: " + err.Error()
	}
	for _, o := range obs {
		sessions = append(sessions, map[string]any{"locator": o.Locator, "attempt": o.AttemptID, "alive": o.Alive})
	}
	counts := map[task.State]int{}
	for _, t := range tickets {
		counts[t["state"].(task.State)]++
	}
	printJSON(io, map[string]any{
		"schema": stateSchema, "ruleset_generation": a.Rules.Generation(), "host": a.Host.Name(),
		"degraded": degraded, "tickets": tickets, "terminals": sessions, "counts": counts,
		"quota":   quotaJSON(ctx, a),
		"native":  monitor.Summarize(native, time.Now(), 10*time.Minute),
		"advisor": monitor.Advisor(a.Rules.Native.Advisor.Enabled, a.Rules.Native.Advisor.MaxCallsPerTask, native),
	})
	return ExitOK, nil
}

func cmdDoctor(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("doctor", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	var checks []check
	add := func(n string, ok bool, d string) { checks = append(checks, check{n, ok, d}) }
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		add("ruleset", false, err.Error())
	} else {
		defer a.Close()
		src := paths.Config
		if _, e := os.Stat(src); e != nil {
			src = "embedded defaults"
		}
		add("ruleset", true, fmt.Sprintf("valid, generation %s (%s)", a.Rules.Generation(), src))
		if a.Store == nil {
			add("ledger", true, "none yet at "+paths.DBPath())
		} else {
			add("ledger", true, fmt.Sprintf("%s schema v%d", paths.DBPath(), store.SchemaVersion()))
		}
		if _, e := a.Host.Inventory(ctx); e != nil {
			add("terminal host "+a.Host.Name(), false, e.Error())
		} else {
			add("terminal host "+a.Host.Name(), true, "reachable")
		}
	}
	if a != nil {
		for _, n := range sortedProviders(a) {
			p := a.Rules.Providers[n]
			if !p.IsEnabled() {
				continue
			}
			if res, ok := provider.Canary(ctx, p.Adapter, provider.ExecRunner); ok {
				switch {
				case !res.Installed:
					add("provider "+n, true, p.Adapter+" CLI not installed (optional)")
				case res.OK():
					add("provider "+n, true, p.Adapter+" "+res.Version+": required flags present")
				default:
					add("provider "+n, false, fmt.Sprintf("%s %s lacks %v", p.Adapter, res.Version, res.Missing))
				}
			}
		}
	}
	if paths, perr := app.ResolvePaths(io.Getenv); perr == nil {
		n, rerr := install.LoadRoles(paths.RolesDir())
		if rerr != nil {
			add("custom roles", false, rerr.Error())
		} else if len(n) > 0 {
			add("custom roles", true, fmt.Sprintf("%d in %s", len(n), paths.RolesDir()))
		}
	}
	_, e := exec.LookPath("tmux")
	add("tmux binary", e == nil, map[bool]string{true: "found", false: "not on PATH"}[e == nil])
	if e == nil {
		out, _ := exec.CommandContext(ctx, "tmux", "-V").Output()
		major, minor, ok := tmuxVersion(string(out))
		add("tmux version", ok && (major > 3 || major == 3 && minor >= 2), strings.TrimSpace(string(out))+" (3.2 or newer needed for per-session environment)")
	}
	_, e = exec.LookPath("acp")
	add("acp on PATH", e == nil, map[bool]string{true: "found", false: "not on PATH; agents run `acp ...`, add ~/.local/bin to PATH (installed hooks use ~/.local/bin/acp directly)"}[e == nil])
	_, e = exec.LookPath("rtk")
	add("rtk (standard setup)", e == nil, map[bool]string{true: "found", false: "not on PATH; required for standard setup, optional for tests"}[e == nil])
	bad := 0
	for _, c := range checks {
		if !c.OK && c.Name != "rtk (standard setup)" && c.Name != "acp on PATH" {
			bad++
		}
	}
	if *asJSON {
		printJSON(io, map[string]any{"ok": bad == 0, "checks": checks})
	} else {
		th := io.theme()
		for _, c := range checks {
			mark := th.Paint("RUN", "ok  ")
			if !c.OK {
				mark = th.Paint("FAIL", "FAIL")
			}
			fmt.Fprintf(io.Out, "%s %-24s %s\n", mark, c.Name, c.Detail)
		}
	}
	if bad > 0 {
		return ExitError, nil
	}
	return ExitOK, nil
}

func sortedProviders(a *app.App) []string {
	var out []string
	for n := range a.Rules.Providers {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func tmuxVersion(s string) (major, minor int, ok bool) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "tmux"))
	s = strings.TrimPrefix(strings.TrimSpace(s), "next-")
	n, _ := fmt.Sscanf(s, "%d.%d", &major, &minor)
	return major, minor, n == 2
}

func quotaJSON(ctx context.Context, a *app.App) []map[string]any {
	out := []map[string]any{}
	if a.Store == nil {
		return out
	}
	a.Store.View(ctx, func(tx *store.Tx) error {
		rows, err := tx.Quotas(time.Now())
		for _, r := range rows {
			out = append(out, map[string]any{"provider": r.Provider, "pool": r.Pool, "percent": r.Percent, "recorded_at": r.RecordedAt, "expires_at": r.ExpiresAt})
		}
		return err
	})
	return out
}
