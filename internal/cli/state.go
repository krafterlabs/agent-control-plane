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
	"acp/internal/buildinfo"
	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/monitor"
	"acp/internal/power"
	"acp/internal/provider"
	"acp/internal/scheduler"
	"acp/internal/store"
	"acp/internal/task"
	upd "acp/internal/update"
	"acp/internal/utils"
)

func cmdState(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("state", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp state [--json]"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	tickets, sessions := []map[string]any{}, []map[string]any{}
	var native []store.NativeEvent
	var agentRows map[string]store.AgentRow
	var ts []task.Ticket
	var ss []store.Session
	degraded, paused := "", false
	verdicts := map[string]string{}
	if a.Store != nil {
		err = a.Store.View(ctx, func(tx *store.Tx) (err error) {
			if ts, err = tx.List(); err != nil {
				return err
			}
			if ss, err = tx.Sessions(); err != nil {
				return err
			}
			for _, t := range ts {
				if t.State != task.Reported {
					continue
				}
				if verdicts[t.ID], err = scheduler.Verdict(tx, t); err != nil {
					return err
				}
			}
			if paused, err = tx.QueuePaused(); err != nil {
				return err
			}
			if native, err = tx.NativeEvents(); err != nil {
				return err
			}
			agentRows, err = tx.AgentActivities()
			return err
		})
		if err != nil {
			return ExitError, err
		}
	}
	act, aerr := collectActivity(ctx, a, ts)
	if aerr != nil {
		degraded = "activity unavailable: " + aerr.Error()
	}
	position := map[string]int{}
	for i, t := range scheduler.AdmissionOrder(ts) {
		position[t.ID] = i + 1
	}
	costs := ticketCosts(a, io.Getenv, ts)
	for _, t := range ts {
		row := addCost(ticketRow(t), costs[t.ID])
		if n := position[t.ID]; n > 0 {
			row["position"], row["priority"] = n, t.Brief.Priority.String()
		}
		if v := verdicts[t.ID]; v != "" {
			row["review"] = v
		}
		if v, ok := act[t.ID]; ok {
			row["activity"] = v
		}
		tickets = append(tickets, row)
	}
	obs, err := a.Host.Inventory(ctx)
	if err != nil {
		degraded = strings.TrimPrefix(degraded+"; terminal inventory unavailable: "+err.Error(), "; ")
	}
	for _, o := range obs {
		sessions = append(sessions, map[string]any{"locator": o.Locator, "attempt": o.AttemptID, "alive": o.Alive})
	}
	agents := describeAgents(runningAgents(a, agentScanner(io.Getenv), obs, err, ss, ts), agentRows)
	counts := map[task.State]int{}
	for _, t := range tickets {
		counts[t["state"].(task.State)]++
	}
	quota, _ := quotaRows(ctx, a)
	adv := monitor.Advisor(a.Rules.Native.Advisor.Enabled, a.Rules.Native.Advisor.MaxCallsPerTask, native)
	if *asJSON {
		printJSON(io, map[string]any{
			"schema": stateSchema, "ruleset_generation": a.Rules.Generation(), "host": a.Host.Name(),
			"degraded": degraded, "tickets": tickets, "queue_paused": paused, "terminals": sessions, "counts": counts, "running_agents": len(agents), "agents": agents,
			"quota":                       quotaJSON(a, quota),
			"native":                      monitor.Summarize(native, time.Now(), 10*time.Minute),
			constants.STATE_FIELD_ADVISOR: adv,
			constants.STATE_FIELD_USAGE:   usageReadings(a.Rules.Usage),
			constants.STATE_FIELD_POWER:   powerJSON(a.Rules.KeepAwake),
		})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "host: %s  ruleset: %s\n", a.Host.Name(), a.Rules.Generation())
	if degraded != "" {
		fmt.Fprintf(io.Out, "degraded: %s\n", utils.Safe(degraded))
	}
	cparts := sortedStateCounts(counts)
	if len(cparts) == 0 {
		cparts = []string{"none"}
	}
	alive := 0
	for _, o := range obs {
		if o.Alive {
			alive++
		}
	}
	fmt.Fprintf(io.Out, "tickets: %d (%s)\n", len(tickets), strings.Join(cparts, ", "))
	fmt.Fprintf(io.Out, "terminals: %d/%d alive\n", alive, len(obs))
	if paused {
		fmt.Fprintln(io.Out, "queue: paused")
	}
	if line := activitySummary(act); line != "" {
		fmt.Fprintf(io.Out, "activity: %s\n", line)
	}
	if q := quotaJSON(a, quota); len(q) == 0 {
		fmt.Fprintln(io.Out, "quota: Unknown")
	} else {
		var qparts []string
		for _, r := range q {
			qparts = append(qparts, fmt.Sprintf("%s %s %d%%", r["provider"], constants.QUOTA_POOL_LABELS[fmt.Sprint(r["pool"])], r["percent"]))
		}
		fmt.Fprintf(io.Out, "quota: %s\n", strings.Join(qparts, ", "))
	}
	fmt.Fprintf(io.Out, "advisor: %s\n", adv.State)
	return ExitOK, nil
}

func cmdDoctor(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("doctor", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp doctor [--json]"}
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
		onBattery, known := powerOnBattery()
		_, detail := power.Describe(a.Rules.KeepAwake, powerRefused(a.Rules.KeepAwake), onBattery, known)
		add(constants.POWER_DOCTOR_CHECK, true, detail)
	}
	if a != nil {
		verByName := map[string]provider.CLIVersion{}
		for _, cv := range provider.HostVersions(ctx, a.Rules, provider.ExecRunner) {
			verByName[cv.Name] = cv
		}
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
				continue
			}
			if cv, ok := verByName[n]; ok {
				if !cv.Installed {
					add("provider "+n, true, p.Adapter+" CLI not installed (optional)")
				} else if cv.Version != "" {
					add("provider "+n, true, p.Adapter+" "+cv.Version)
				} else {
					add("provider "+n, true, p.Adapter+" CLI found")
				}
			}
		}
	}
	bi := buildinfo.Current(Version)
	add("acp version", true, fmt.Sprintf("%s (%s/%s)", bi.Version, bi.OS, bi.Arch))
	if paths, perr := app.ResolvePaths(io.Getenv); perr == nil {
		if c, ok, cerr := upd.ReadCache(paths.State); cerr == nil && ok && upd.Newer(Version, c.Latest) {
			add("acp update", true, fmt.Sprintf("newer release %s available (run `acp update`)", c.Latest))
		}
		if l, lerr := resolveLayout(io.Getenv, paths.State); lerr == nil {
			addInstallCheck(add, l)
		}
		n, rerr := install.LoadRoles(paths.RolesDir())
		if rerr != nil {
			add("custom roles", false, rerr.Error())
		} else if len(n) > 0 {
			add("custom roles", true, fmt.Sprintf("%d in %s", len(n), paths.RolesDir()))
		}
	}
	if backend := io.Getenv(constants.ENV_ACP_BACKEND); backend == "" || backend == constants.TMUX_BIN {
		_, e := exec.LookPath(constants.TMUX_BIN)
		tmuxHint := "not on PATH (install tmux 3.2+: brew install tmux or sudo apt install tmux)"
		if e == nil {
			tmuxHint = "found"
		}
		add("tmux binary", e == nil, tmuxHint)
		if e == nil {
			out, _ := exec.CommandContext(ctx, "tmux", "-V").Output()
			major, minor, ok := tmuxVersion(string(out))
			add("tmux version", ok && (major > 3 || major == 3 && minor >= 2), strings.TrimSpace(string(out))+" (3.2 or newer needed for per-session environment)")
		}
	}
	_, e := exec.LookPath("acp")
	add("acp on PATH", e == nil, map[bool]string{true: "found", false: "not on PATH; agents run `acp ...`, add ~/.local/bin to PATH (installed hooks use ~/.local/bin/acp directly)"}[e == nil])
	bad := 0
	for _, c := range checks {
		if !c.OK && c.Name != "acp on PATH" {
			bad++
		}
	}
	if *asJSON {
		printJSON(io, map[string]any{"ok": bad == 0, "checks": checks})
	} else {
		th := io.theme()
		for _, c := range checks {
			mark := paint(th, constants.COLOR_RUN, "ok  ")
			if !c.OK {
				mark = paint(th, constants.COLOR_FAIL, "FAIL")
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

func sortedStateCounts(counts map[task.State]int) []string {
	var keys []string
	for k, n := range counts {
		if n > 0 {
			keys = append(keys, string(k))
		}
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%s=%d", k, counts[task.State(k)]))
	}
	return out
}

func addInstallCheck(add func(string, bool, string), l install.Layout) {
	st, err := l.Status(Version)
	switch {
	case err != nil:
		add("host setup", false, err.Error())
	case st.Generation == 0:
		add("host setup", true, "not installed (run `acp setup -g`)")
	case st.Stale:
		add("host setup", true, fmt.Sprintf("installed %s != %s (run `acp setup -g`)", st.Version, Version))
	default:
		add("host setup", true, fmt.Sprintf("generation %d (%s, %d files)", st.Generation, st.Version, st.Files))
	}
}
