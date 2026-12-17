package cli

import (
	"context"
	"os"
	"os/exec"
	"strconv"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/monitor"
	"acp/internal/proc"
	"acp/internal/provider"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/tui"
)

func (d dashSource) SetRole(ctx context.Context, r tui.RoleRequest) error {
	return d.a.Sess.Assign(ctx, session.ProcFS{}, os.Getpid(), agentNames(d.a), r.PID, r.Birth, r.Role)
}

func (d dashSource) appStatuses() []tui.AppStatus {
	l, err := resolveLayout(d.getenv, d.a.Paths.State)
	if err != nil {
		return nil
	}
	roles, err := install.Roles()
	if err != nil {
		return nil
	}
	var out []tui.AppStatus
	for _, a := range l.Apps(roles) {
		bin := a.Name
		if a.Name == "cursor" {
			bin = "cursor-agent"
		}
		_, lerr := exec.LookPath(bin)
		out = append(out, tui.AppStatus{Name: a.Name, Found: lerr == nil, Roles: a.Roles, Skills: a.Skills, Hooks: a.Hooks})
	}
	if _, ok := d.a.Rules.Providers["agy"]; ok {
		_, lerr := exec.LookPath("agy")
		out = append(out, tui.AppStatus{Name: "agy", Found: lerr == nil, Roles: "-", Skills: "-", Hooks: "not supported"})
	}
	return out
}

func agentScanner(getenv func(string) string) session.Scanner {
	if getenv(constants.ENV_ACP_BACKEND) == "fake" || getenv(constants.ENV_ACP_AGENT_SCAN) == "off" {
		return nil
	}
	return session.ProcFS{}
}

func agentNames(a *app.App) map[string][]string {
	names := map[string][]string{"claude": {"claude"}, "codex": {"codex"}, "gemini": {"gemini"}, "agy": {"agy"}, "cursor": {"cursor-agent"}}
	for k, v := range provider.ForeignNames(a.Rules) {
		if _, known := names[k]; !known {
			names[k] = v
		}
	}
	return names
}

func subSummaries(parents []monitor.Parent) []tui.SubSummary {
	var out []tui.SubSummary
	for _, p := range parents {
		s := tui.SubSummary{Parent: p.ACPSession, Running: p.Running, Done: p.Done, Stale: p.Stale, Source: p.Source}
		if s.Parent == "" {
			s.Parent = p.Parent
		}
		for _, sub := range p.Subs {
			s.Subs = append(s.Subs, tui.Sub{ID: sub.ID, State: string(sub.State), Since: sub.Since})
		}
		out = append(out, s)
	}
	return out
}

func withRunningAgents(ss []tui.Session, births map[string]string, running []session.Running, cwd func(int) string) []tui.Session {
	byBirth := map[string]session.Running{}
	for _, r := range running {
		byBirth[r.Birth] = r
	}
	out := append([]tui.Session(nil), ss...)
	for i, s := range out {
		if r, ok := byBirth[births[s.ID]]; ok && s.State == "live" && s.Ticket == "" {
			out[i].App, out[i].Dir, out[i].PID, out[i].Birth = r.App, cwd(r.PID), r.PID, r.Birth
			delete(byBirth, r.Birth)
		}
	}
	enrolled := map[string]bool{}
	for _, s := range ss {
		enrolled[births[s.ID]] = true
	}
	for _, r := range running {
		if !enrolled[r.Birth] {
			out = append(out, tui.Session{ID: "pid-" + strconv.Itoa(r.PID), State: "live", App: r.App, Dir: cwd(r.PID), PID: r.PID, Birth: r.Birth})
		}
	}
	return out
}

func agentSessions(a *app.App, scan session.Scanner, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket) []tui.Session {
	out := dashSessions(session.ProcFS{}, obs, obsErr, ss, ts)
	if scan == nil || obsErr != nil {
		return out
	}
	running, err := a.Sess.Agents(scan, agentNames(a), obs)
	if err != nil {
		return out
	}
	births := map[string]string{}
	for _, s := range ss {
		births[s.ID] = s.Birth
	}
	return withRunningAgents(out, births, running, proc.Cwd)
}

func runningAgents(ss []tui.Session) int {
	n := 0
	for _, s := range ss {
		if s.Ticket == "" && s.State == "live" {
			n++
		}
	}
	return n
}
