package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/types"
	"acp/internal/usage"
)

var quotaCommand = func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

func refreshQuota(ctx context.Context, a *app.App, getenv func(string) string) {
	home := getenv(constants.ENV_HOME)
	if a.Store == nil || home == "" {
		return
	}
	read := map[string][]types.UsageQuota{}
	for _, n := range sortedProviders(a) {
		p := a.Rules.Providers[n]
		if !p.IsEnabled() {
			continue
		}
		source := p.Adapter
		if p.QuotaSource != "" {
			source = p.QuotaSource
		}
		if _, done := read[source]; !done {
			read[source] = readQuota(ctx, a.Paths.State, home, source, getenv)
		}
		storeQuota(ctx, a.Store, n, read[source])
	}
}

func readQuota(ctx context.Context, state, home, adapter string, getenv func(string) string) []types.UsageQuota {
	switch adapter {
	case constants.QUOTA_ADAPTER_CODEX:
		dir := getenv(constants.ENV_CODEX_HOME)
		if dir == "" {
			dir = filepath.Join(home, ".codex")
		}
		return usage.CodexQuota(dir)
	case constants.QUOTA_ADAPTER_CLAUDE:
		dir := getenv(constants.ENV_CLAUDE_CONFIG_DIR)
		if dir == "" {
			dir = home
		}
		path := filepath.Join(dir, ".claude.json")
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		got := usage.ClaudeQuota(b)
		if len(got) > 0 && time.Since(got[0].At) < constants.QUOTA_COMMAND_EVERY {
			return got
		}
		if out, ran := runQuotaCommand(ctx, state, adapter, "claude", "-p", "/usage", "--output-format", "json", "--no-session-persistence"); ran {
			if fresh := usage.ClaudeUsageQuota(out, time.Now()); len(fresh) > 0 {
				return fresh
			}
			if b, err := os.ReadFile(path); err == nil {
				return usage.ClaudeQuota(b)
			}
		}
		return got
	case constants.QUOTA_ADAPTER_GROK:
		if out, ran := runQuotaCommand(ctx, state, adapter, "grok", "usage", "--json"); ran {
			return usage.GrokQuota(out, time.Now())
		}
	case constants.QUOTA_ADAPTER_GEMINI:
		if _, err := os.Stat(filepath.Join(home, ".gemini", "antigravity-cli")); err != nil {
			return nil
		}
		if out, ran := runQuotaCommand(ctx, state, adapter, "agy", "-p", "/quota", "--output-format", "json"); ran {
			return usage.AgyQuota(out, time.Now())
		}
	}
	return nil
}

func runQuotaCommand(ctx context.Context, state, adapter, name string, args ...string) ([]byte, bool) {
	dir := filepath.Join(state, "quota")
	if os.MkdirAll(dir, 0o700) != nil {
		return nil, false
	}
	stamp := filepath.Join(dir, adapter+".stamp")
	if fi, err := os.Stat(stamp); err == nil && time.Since(fi.ModTime()) < constants.QUOTA_COMMAND_EVERY {
		return nil, false
	}
	if os.WriteFile(stamp, nil, 0o600) != nil {
		return nil, false
	}
	now := time.Now()
	_ = os.Chtimes(stamp, now, now)
	ctx, cancel := context.WithTimeout(ctx, constants.QUOTA_COMMAND_TIMEOUT)
	defer cancel()
	out, err := quotaCommand(ctx, dir, name, args...)
	return out, err == nil
}

func storeQuota(ctx context.Context, st *store.Store, provider string, got []types.UsageQuota) {
	if len(got) == 0 {
		return
	}
	_ = st.Tx(ctx, func(tx *store.Tx) error {
		have, err := tx.Quotas(time.Now())
		if err != nil {
			return err
		}
	next:
		for _, g := range got {
			if !g.Resets.After(time.Now()) {
				continue
			}
			for _, h := range have {
				if h.Provider == provider && h.Pool == g.Pool && h.RecordedAt.UnixMilli() >= g.At.UnixMilli() {
					continue next
				}
			}
			if err := tx.PutQuota(provider, g.Pool, g.Percent, g.At, g.Resets); err != nil {
				return err
			}
		}
		return nil
	})
}

func (q *quotaTimer) start(refresh func()) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.running || time.Since(q.at) < constants.QUOTA_DASHBOARD_EVERY {
		return
	}
	q.running, q.at = true, time.Now()
	go func() {
		refresh()
		q.mu.Lock()
		q.running = false
		q.mu.Unlock()
	}()
}
