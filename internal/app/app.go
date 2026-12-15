package app

import (
	"context"
	"os"
	"path/filepath"
)

func ResolvePaths(getenv Env) (Paths, error) {
	if h := getenv("ACP_HOME"); h != "" {
		return Paths{State: filepath.Join(h, "state"), Config: filepath.Join(h, "config", "config.yml")}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	cfg, st := getenv("XDG_CONFIG_HOME"), getenv("XDG_STATE_HOME")
	if cfg == "" {
		cfg = filepath.Join(home, ".config")
	}
	if st == "" {
		st = filepath.Join(home, ".local", "state")
	}
	return Paths{State: filepath.Join(st, "acp"), Config: filepath.Join(cfg, "acp", "config.yml")}, nil
}

func (p Paths) DBPath() string { return filepath.Join(p.State, "acp.db") }

func (p Paths) RolesDir() string { return filepath.Join(filepath.Dir(p.Config), "roles") }

func Open(ctx context.Context, getenv func(string) string, opt Options) (*App, error) {
	a, cleanup, err := initApp(ctx, Env(getenv), opt)
	if err != nil {
		return nil, err
	}
	a.cleanup = cleanup
	return a, nil
}

func (a *App) Close() {
	if a.cleanup != nil {
		a.cleanup()
	}
}
