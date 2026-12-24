package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/power"
	"acp/internal/provider"
	"acp/internal/scheduler"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/task"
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
	rules.KnowRoles(roleAccess(p.RolesDir()))
	if err := rules.CheckReviewRoles(); err != nil {
		return nil, fmt.Errorf("%s: %w", p.Config, err)
	}
	removed, err := install.RemovedRoles(p.RolesDir())
	if err != nil {
		return nil, err
	}
	rules.Remove(removed)
	return rules, nil
}

func CheckRoles(p Paths, data []byte) error {
	rules, err := config.Parse(data)
	if err != nil {
		return err
	}
	rules.KnowRoles(roleAccess(p.RolesDir()))
	return rules.CheckReviewRoles()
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
	return &scheduler.Scheduler{
		Store: st, Host: host, Rules: rules, BriefDir: briefs,
		Argv:       keepAwake(rules.KeepAwake, provider.Argv(rules, briefs, claudeDir())),
		Launchable: provider.Launchable(rules, exec.LookPath),
	}
}

func ProvideSessions(st *store.Store, host terminal.Host) *session.Manager {
	return &session.Manager{Store: st, Host: host}
}

func claudeDir() string {
	if dir := os.Getenv(constants.ENV_CLAUDE_CONFIG_DIR); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, constants.CLAUDE_DIR)
}

func roleAccess(dir string) map[string]bool {
	custom, _ := install.LoadRoles(dir)
	all, _ := install.Roles(custom...)
	readOnly := make(map[string]bool, len(all))
	for _, r := range all {
		readOnly[r.Name] = r.ReadOnly
	}
	return readOnly
}

func keepAwake(mode string, argv func(task.Ticket) []string) func(task.Ticket) []string {
	return func(t task.Ticket) []string {
		a := argv(t)
		if len(a) == 0 {
			return a
		}
		return power.KeepAwakeArgv(mode, runtime.GOOS, exec.LookPath, a)
	}
}
