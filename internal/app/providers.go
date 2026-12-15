package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/provider"
	"acp/internal/scheduler"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/terminal"
	"acp/internal/terminal/fake"
	"acp/internal/terminal/tmux"
)

func NewApp(p Paths, rules *config.Ruleset, st *store.Store, host terminal.Host, sched *scheduler.Scheduler, sess *session.Manager) *App {
	return &App{Paths: p, Rules: rules, Store: st, Host: host, Sched: sched, Sess: sess}
}

func ProvideRules(p Paths) (*config.Ruleset, error) {
	rules, err := config.Load(p.Config)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.Config, err)
	}
	return rules, nil
}

func ProvideHost(env Env) (terminal.Host, error) {
	switch b := env(constants.ENV_ACP_BACKEND); b {
	case "", "tmux":
		sock := env(constants.ENV_ACP_TMUX_SOCKET)
		if sock == "" {
			sock = "acp"
		}
		return tmux.New(sock), nil
	case "fake":
		return fake.New(), nil
	default:
		return nil, fmt.Errorf("unsupported backend %q (tmux or fake)", b)
	}
}

func ProvideStore(ctx context.Context, p Paths, opt Options) (*store.Store, func(), error) {
	if _, err := os.Stat(p.DBPath()); opt.NoCreate {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, func() {}, nil
		}
		if err != nil {
			return nil, nil, err
		}
	}
	if err := os.MkdirAll(p.State, 0o700); err != nil {
		return nil, nil, err
	}
	st, err := store.Open(ctx, p.DBPath())
	if err != nil {
		return nil, nil, err
	}
	return st, func() { st.Close() }, nil
}

func ProvideScheduler(st *store.Store, host terminal.Host, rules *config.Ruleset, p Paths) *scheduler.Scheduler {
	briefs := filepath.Join(p.State, "briefs")
	mgr := &session.Manager{Store: st, Host: host}
	names := provider.ForeignNames(rules)
	return &scheduler.Scheduler{
		Store: st, Host: host, Rules: rules, BriefDir: briefs,
		Foreign: func(ctx context.Context) map[string]int {
			n, err := mgr.Foreign(ctx, session.ProcFS{}, names)
			if err != nil {
				return nil
			}
			return n
		},
		Argv:       provider.Argv(rules, briefs),
		Launchable: provider.Launchable(rules),
	}
}

func ProvideSessions(st *store.Store, host terminal.Host) *session.Manager {
	return &session.Manager{Store: st, Host: host}
}
