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

func runningAgents(a *app.App, scan session.Scanner, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket) []types.Agent {
	var running []session.Running
	if scan != nil && obsErr == nil {
		running, _ = a.Sess.Agents(scan, agentNames(a), obs)
	}
	return liveAgents(session.ProcFS{}, obs, obsErr, ss, ts, running)
}

func liveAgents(p session.Proc, obs []terminal.Observation, obsErr error, ss []store.Session, ts []task.Ticket, running []session.Running) []types.Agent {
	attempts, ids := map[string]bool{}, map[string]bool{}
	for _, t := range ts {
		if t.Attempt != "" {
			attempts[t.Attempt] = true
		}
		ids[task.SessionID(t.ID)] = true
	}
	apps := map[string]string{}
	for _, r := range running {
		apps[r.Birth] = r.App
	}
	enrolled, out := map[string]bool{}, []types.Agent{}
	for _, s := range ss {
		enrolled[s.Birth] = true
		if !attempts[s.Attempt] && !ids[s.ID] && session.Liveness(p, obs, obsErr, s) == "live" {
			out = append(out, types.Agent{Birth: s.Birth, Provider: apps[s.Birth], State: constants.ACTIVITY_UNKNOWN})
		}
	}
	for _, r := range running {
		if !enrolled[r.Birth] {
			out = append(out, types.Agent{Birth: r.Birth, Provider: r.App, State: constants.ACTIVITY_UNKNOWN})
		}
	}
	return out
}

func describeAgents(agents []types.Agent, rows map[string]store.AgentRow) []types.Agent {
	for i, a := range agents {
		r, ok := rows[a.Birth]
		if !ok {
			continue
		}
		agents[i].State, agents[i].Folder, agents[i].Tool, agents[i].Since = r.State, r.Folder, r.Tool, r.TS
		if a.Provider == "" {
			agents[i].Provider = r.Provider
		}
	}
	return agents
}

func usageReadings(cfg config.UsageConfig) []types.UsageReading {
	home, err := os.UserHomeDir()
	if !cfg.Enabled || err != nil {
		return nil
	}
	return usage.Collect(home, os.Getenv(constants.ENV_CLAUDE_CONFIG_DIR), cfg, time.Now())
}
