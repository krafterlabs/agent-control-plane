package cli

import (
	"os"
	"time"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/provider"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/types"
	"acp/internal/usage"
)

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

func runningAgents(a *app.App, scan session.Scanner, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket) int {
	var running []session.Running
	if scan != nil && obsErr == nil {
		running, _ = a.Sess.Agents(scan, agentNames(a), obs)
	}
	return countRunning(session.ProcFS{}, obs, obsErr, ss, ts, running)
}

func countRunning(p session.Proc, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket, running []session.Running) int {
	attempts, ids := map[string]bool{}, map[string]bool{}
	for _, t := range ts {
		if t.Attempt != "" {
			attempts[t.Attempt] = true
		}
		ids[task.SessionID(t.ID)] = true
	}
	enrolled, n := map[string]bool{}, 0
	for _, s := range ss {
		enrolled[s.Birth] = true
		if !attempts[s.Attempt] && !ids[s.ID] && session.Liveness(p, obs, obsErr, s) == "live" {
			n++
		}
	}
	for _, r := range running {
		if !enrolled[r.Birth] {
			n++
		}
	}
	return n
}

func usageReadings(cfg config.UsageConfig) []types.UsageReading {
	home, err := os.UserHomeDir()
	if !cfg.Enabled || err != nil {
		return nil
	}
	return usage.Collect(home, cfg, time.Now())
}
