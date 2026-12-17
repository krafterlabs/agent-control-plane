package tui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"acp/internal/types"
)

func clean(s string, multiline bool) string {
	s = ansi.Strip(s)
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' && multiline:
			return r
		case r == '\n' || r == '\t' || r == '\r':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
}

func cleanSnapshot(s Snapshot) Snapshot {
	out := s
	out.Version = clean(s.Version, false)
	out.Host, out.Degraded, out.Advisor = clean(s.Host, false), clean(s.Degraded, false), clean(s.Advisor, false)
	out.Quota = nil
	for _, q := range s.Quota {
		q.Provider = clean(q.Provider, false)
		windows := make([]QuotaWindow, len(q.Windows))
		for i, w := range q.Windows {
			windows[i] = QuotaWindow{Label: clean(w.Label, false), Percent: w.Percent, Resets: w.Resets}
		}
		q.Windows = windows
		out.Quota = append(out.Quota, q)
	}
	out.Tickets = make([]Ticket, len(s.Tickets))
	for i, t := range s.Tickets {
		deps := make([]string, len(t.Deps))
		for j, d := range t.Deps {
			deps[j] = clean(d, false)
		}
		out.Tickets[i] = Ticket{ID: clean(t.ID, false), State: clean(t.State, false), Role: clean(t.Role, false), Name: clean(t.Name, false),
			Provider: clean(t.Provider, false), Profile: clean(t.Profile, false), Model: clean(t.Model, false), Effort: clean(t.Effort, false), Owner: clean(t.Owner, false), Reason: clean(t.Reason, false),
			Scope: clean(t.Scope, false), Attempt: clean(t.Attempt, false), Generation: t.Generation, StartedAt: t.StartedAt, UpdatedAt: t.UpdatedAt, Deps: deps, Layer: t.Layer,
			Activity: types.Activity{State: clean(t.Activity.State, false), Source: clean(t.Activity.Source, false), Heuristic: t.Activity.Heuristic, Since: t.Activity.Since}}
	}
	out.Sessions = make([]Session, len(s.Sessions))
	for i, x := range s.Sessions {
		out.Sessions[i] = Session{ID: clean(x.ID, false), Role: clean(x.Role, false), Ticket: clean(x.Ticket, false), State: clean(x.State, false),
			App: clean(x.App, false), Dir: clean(x.Dir, false), PID: x.PID, Birth: clean(x.Birth, false)}
	}
	out.Native = make([]SubSummary, len(s.Native))
	for i, n := range s.Native {
		n.Parent, n.Source = clean(n.Parent, false), clean(n.Source, false)
		subs := make([]Sub, len(n.Subs))
		for j, s := range n.Subs {
			subs[j] = Sub{ID: clean(s.ID, false), State: clean(s.State, false), Since: s.Since}
		}
		n.Subs = subs
		out.Native[i] = n
	}
	out.Routes = make([]RouteEntry, len(s.Routes))
	for i, r := range s.Routes {
		out.Routes[i] = RouteEntry{Role: clean(r.Role, false), Band: clean(r.Band, false), Profiles: clean(r.Profiles, false), Chosen: clean(r.Chosen, false), Why: clean(r.Why, false)}
	}
	out.Installed = make([]InstalledEntry, len(s.Installed))
	for i, in := range s.Installed {
		out.Installed[i] = InstalledEntry{Host: clean(in.Host, false), Path: clean(in.Path, false), Version: clean(in.Version, false), Status: clean(in.Status, false)}
	}
	out.Usage = make([]UsageEntry, len(s.Usage))
	for i, u := range s.Usage {
		u.Provider, u.Source = clean(u.Provider, false), clean(u.Source, false)
		out.Usage[i] = u
	}
	out.Versions = make([]VersionEntry, len(s.Versions))
	for i, v := range s.Versions {
		v.Name, v.Version = clean(v.Name, false), clean(v.Version, false)
		out.Versions[i] = v
	}
	out.Apps = make([]AppStatus, len(s.Apps))
	for i, a := range s.Apps {
		out.Apps[i] = AppStatus{Name: clean(a.Name, false), Found: a.Found, Roles: clean(a.Roles, false), Skills: clean(a.Skills, false), Hooks: clean(a.Hooks, false)}
	}
	return out
}

func cleanDetail(d Detail) Detail {
	out := Detail{Output: clean(d.Output, true), OutputErr: clean(d.OutputErr, false), Task: clean(d.Task, true), Report: clean(d.Report, true)}
	for _, l := range d.Log {
		out.Log = append(out.Log, clean(l, false))
	}
	return out
}
