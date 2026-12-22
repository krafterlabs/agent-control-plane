package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/types"
	"acp/internal/usage"
	"acp/internal/utils"
)

var quotaCommand = func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

func refreshQuota(ctx context.Context, a *app.App, getenv func(string) string, force bool) {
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
			read[source] = readQuota(ctx, a.Paths.State, home, source, getenv, force)
		}
		storeQuota(ctx, a.Store, n, read[source])
	}
}

func readQuota(ctx context.Context, state, home, adapter string, getenv func(string) string, force bool) []types.UsageQuota {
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
		return readClaudeQuota(ctx, state, filepath.Join(dir, ".claude.json"), force)
	case constants.QUOTA_ADAPTER_GROK:
		if out, ran := runQuotaCommand(ctx, state, adapter, force, "grok", "usage", "--json"); ran {
			return usage.GrokQuota(out, time.Now())
		}
	case constants.QUOTA_ADAPTER_GEMINI:
		if _, err := os.Stat(filepath.Join(home, ".gemini", "antigravity-cli")); err != nil {
			return nil
		}
		if out, ran := runQuotaCommand(ctx, state, adapter, force, "agy", "-p", "/quota", "--output-format", "json"); ran {
			return usage.AgyQuota(out, time.Now())
		}
	}
	return nil
}

func readClaudeQuota(ctx context.Context, state, path string, force bool) []types.UsageQuota {
	live := readStatusLineQuota(filepath.Join(state, constants.QUOTA_DIR, constants.QUOTA_STATUSLINE_FILE))
	b, err := os.ReadFile(path)
	var cached []types.UsageQuota
	if err == nil {
		cached = usage.ClaudeQuota(b)
	}
	windows := 0
	for _, q := range live {
		if q.Pool == constants.QUOTA_POOL_FIVE_HOUR || q.Pool == constants.QUOTA_POOL_SEVEN_DAY {
			windows++
		}
	}
	if err != nil || windows == 2 || (!force && len(cached) > 0 && time.Since(cached[0].At) < constants.QUOTA_COMMAND_EVERY) {
		return usage.NewestQuota(cached, live)
	}
	if out, ran := runQuotaCommand(ctx, state, constants.QUOTA_ADAPTER_CLAUDE, force, "claude", "-p", "/usage", "--output-format", "json", "--no-session-persistence"); ran {
		if fresh := usage.ClaudeUsageQuota(out, time.Now()); len(fresh) > 0 {
			return usage.NewestQuota(usage.NewestQuota(fresh, cached), live)
		}
		if b, err := os.ReadFile(path); err == nil {
			cached = usage.ClaudeQuota(b)
		}
	}
	return usage.NewestQuota(cached, live)
}

func readStatusLineQuota(path string) []types.UsageQuota {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > constants.QUOTA_STATUSLINE_MAX {
		return nil
	}
	if age := time.Since(fi.ModTime()); age >= constants.QUOTA_STATUSLINE_STALE_AFTER || age < -constants.QUOTA_STATUSLINE_SKEW {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(usage.ClaudeStatusLineQuota(b, fi.ModTime()), func(q types.UsageQuota) bool {
		return !q.Resets.After(time.Now())
	})
}

func runQuotaCommand(ctx context.Context, state, adapter string, force bool, name string, args ...string) ([]byte, bool) {
	dir := filepath.Join(state, constants.QUOTA_DIR)
	unlock, err := utils.LockFile(filepath.Join(dir, adapter+constants.LOCK_FILE_SUFFIX))
	if err != nil {
		return nil, false
	}
	defer unlock()
	stamp := filepath.Join(dir, adapter+".stamp")
	if fi, err := os.Stat(stamp); !force && err == nil && time.Since(fi.ModTime()) < constants.QUOTA_COMMAND_EVERY {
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
	if err != nil {
		retry := time.Now().Add(constants.QUOTA_COMMAND_RETRY - constants.QUOTA_COMMAND_EVERY)
		_ = os.Chtimes(stamp, retry, retry)
	}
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
