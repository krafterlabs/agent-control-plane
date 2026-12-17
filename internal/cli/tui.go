package cli

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/graph"
	"acp/internal/monitor"
	"acp/internal/proc"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/tui"
)

func scopeString(s task.Scope) string {
	switch {
	case s.Unbounded():
		return "unbounded"
	case s.ReadOnly():
		return "read-only"
	}
	return strings.Join(s.Paths, ", ")
}

func (d dashSource) Snapshot(ctx context.Context) (tui.Snapshot, error) {
	snap := tui.Snapshot{At: time.Now(), Host: d.a.Host.Name(), Version: Version}
	if d.quota != nil {
		d.quota.start(func() { refreshQuota(context.Background(), d.a, d.getenv) })
	}
	var native []store.NativeEvent
	var ts []task.Ticket
	var sessions []store.Session
	if d.a.Store != nil {
		err := d.a.Store.View(ctx, func(tx *store.Tx) (err error) {
			ts, err = tx.List()
			if err != nil {
				return err
			}
			if sessions, err = tx.Sessions(); err != nil {
				return err
			}
			updated, err := tx.TicketUpdated()
			if err != nil {
				return err
			}
			layers := map[string]int{}
			for _, n := range graph.Build(ts, time.Time{}).Nodes {
				layers[n.ID] = n.Layer
			}
			for _, t := range ts {
				var deps []string
				for _, x := range t.Deps {
					deps = append(deps, x.On)
				}
				prof := d.a.Rules.Profiles[t.Profile]
				provider := t.Provider
				if provider == "" {
					provider = prof.Provider
				}
				model := prof.Model
				if model == "" {
					model = d.a.Rules.Models[prof.ModelRef]
				}
				var started time.Time
				if t.ReservedAt > 0 {
					started = time.UnixMilli(t.ReservedAt)
				}
				upd := updated[t.ID]
				if upd.IsZero() {
					upd = started
				}
				snap.Tickets = append(snap.Tickets, tui.Ticket{ID: t.ID, State: string(t.State), Role: t.Brief.Role, Name: t.Brief.Name,
					Provider: provider, Profile: t.Profile, Model: model, Effort: prof.Effort, Owner: t.Owner, Reason: t.Reason, Scope: scopeString(t.Brief.Scope),
					Attempt: t.Attempt, Generation: t.Generation, StartedAt: started, UpdatedAt: upd, Deps: deps, Layer: layers[t.ID]})
			}
			native, err = tx.NativeEvents()
			return err
		})
		if err != nil {
			return snap, err
		}
	}
	act, aerr := collectActivity(ctx, d.a, ts)
	if aerr != nil {
		snap.Degraded = "activity unavailable"
	}
	for i := range snap.Tickets {
		snap.Tickets[i].Activity = act[snap.Tickets[i].ID]
	}
	obs, ierr := d.a.Host.Inventory(ctx)
	if ierr != nil {
		snap.Degraded = strings.TrimPrefix(snap.Degraded+"; terminal inventory unavailable", "; ")
	}
	snap.Sessions = dashSessions(session.ProcFS{}, obs, ierr, sessions, ts)
	if d.scan != nil && ierr == nil {
		if running, err := d.a.Sess.Agents(d.scan, agentNames(d.a), obs); err == nil {
			births := map[string]string{}
			for _, s := range sessions {
				births[s.ID] = s.Birth
			}
			snap.Sessions = withRunningAgents(snap.Sessions, births, running, proc.Cwd)
		}
	}
	snap.Native = subSummaries(monitor.Summarize(native, time.Now(), 10*time.Minute))
	snap.Apps = d.appStatuses()
	snap.Quota = d.quotaEntries(ctx)
	snap.Routes = d.routeEntries()
	snap.Installed = d.installedEntries()
	for _, u := range d.usage.get(d.a.Rules.Usage, snap.At) {
		snap.Usage = append(snap.Usage, tui.UsageEntry{
			Provider: u.Provider, Source: u.Source, Tokens: u.Tokens, Percent: u.Percent, Known: u.Known, Off: u.Off,
		})
	}
	snap.Advisor = monitor.Advisor(d.a.Rules.Native.Advisor.Enabled, d.a.Rules.Native.Advisor.MaxCallsPerTask, native).State
	return snap, nil
}

func (d dashSource) Detail(ctx context.Context, id string) (tui.Detail, error) {
	var det tui.Detail
	if d.a.Store == nil {
		return det, nil
	}
	err := d.a.Store.View(ctx, func(tx *store.Tx) error {
		evs, err := tx.Events(id)
		for _, e := range evs {
			det.Log = append(det.Log, fmt.Sprintf("%d %s %s", e.Seq, e.Kind, e.Detail))
			if e.Kind == "report" {
				det.Report = e.Detail
			}
		}
		if err != nil {
			return err
		}
		ts, err := tx.List()
		for _, t := range ts {
			if t.ID == id {
				det.Task = clipText(t.Brief.Text, constants.DETAIL_TASK_MAX)
			}
		}
		return err
	})
	if err != nil {
		return det, err
	}
	out, rerr := d.a.Sess.Read(ctx, task.SessionID(id), 60)
	if rerr != nil {
		det.OutputErr = rerr.Error()
	} else {
		det.Output = out
	}
	return det, nil
}

func (d dashSource) Close(ctx context.Context, r tui.CloseRequest) error {
	if err := d.a.Sched.OperatorClose(ctx, r.ID, r.Attempt, task.Disposition(r.Disposition), r.Reason); err != nil {
		return err
	}

	_, err := d.a.Sched.Tick(ctx)
	return err
}

func cmdTUI(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("tui", io)
	ascii := fs.Bool("ascii", false, "ASCII borders and glyphs")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp tui [--ascii]"}
	}
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return ExitError, fmt.Errorf("the dashboard needs an interactive terminal")
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	src := dashSource{a: a, usage: &usageCache{}, getenv: io.Getenv, scan: agentScanner(io.Getenv), quota: &quotaTimer{}}
	m := tui.New(src, src, tui.ThemeFromEnv(io.Getenv, *ascii))
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return ExitError, err
	}
	return ExitOK, nil
}

func (d dashSource) quotaEntries(ctx context.Context) []tui.QuotaEntry {
	var cur map[string]int
	windows := map[string][]tui.QuotaWindow{}
	oldest := map[string]time.Time{}
	if d.a.Store != nil {
		d.a.Store.View(ctx, func(tx *store.Tx) error {
			rows, err := tx.Quotas(time.Now())
			cur = store.MaxQuota(rows)
			for _, r := range rows {
				if t, ok := oldest[r.Provider]; !ok || r.RecordedAt.Before(t) {
					oldest[r.Provider] = r.RecordedAt
				}
				windows[r.Provider] = append(windows[r.Provider], tui.QuotaWindow{Label: constants.QUOTA_POOL_LABELS[r.Pool], Percent: r.Percent, Resets: r.ExpiresAt})
			}
			return err
		})
	}
	var out []tui.QuotaEntry
	for _, n := range sortedProviders(d.a) {
		v, ok := cur[n]
		out = append(out, tui.QuotaEntry{Provider: n, Percent: v, Ceiling: d.a.Rules.Providers[n].QuotaCeilingPct, Known: ok, Off: !d.a.Rules.Providers[n].IsEnabled(), Windows: windows[n], RecordedAt: oldest[n]})
	}
	return out
}

func (d dashSource) routeEntries() []tui.RouteEntry {
	roles := make([]string, 0, len(d.a.Rules.Routes))
	for r := range d.a.Rules.Routes {
		roles = append(roles, r)
	}
	sort.Strings(roles)
	var out []tui.RouteEntry
	for _, role := range roles {
		bands := d.a.Rules.Routes[role]
		for _, band := range []string{"small", "normal", "complex"} {
			if profs := bands[band]; len(profs) > 0 {
				out = append(out, tui.RouteEntry{Role: role, Band: band, Profiles: strings.Join(profs, ", ")})
			}
		}
	}
	return out
}

func (d dashSource) installedEntries() []tui.InstalledEntry {
	l, err := resolveLayout(d.getenv, d.a.Paths.State)
	if err != nil {
		return nil
	}
	st, err := l.Status(Version)
	if err != nil {
		return []tui.InstalledEntry{{Host: "all", Status: "error"}}
	}
	if st.Generation == 0 {
		return []tui.InstalledEntry{{Host: "all", Status: "not installed"}}
	}
	status := fmt.Sprintf("gen %d", st.Generation)
	if st.Stale {
		status += " (stale)"
	}
	return []tui.InstalledEntry{{Host: "all", Version: st.Version, Status: status}}
}

func clipText(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
