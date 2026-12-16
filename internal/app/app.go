package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"acp/internal/constants"
)

func ResolvePaths(getenv Env) (Paths, error) {
	if h := getenv(constants.ENV_ACP_HOME); h != "" {
		abs, err := filepath.Abs(h)
		if err != nil {
			return Paths{}, fmt.Errorf("%s: %w", constants.ENV_ACP_HOME, err)
		}
		return Paths{State: filepath.Join(abs, "state"), Config: filepath.Join(abs, "config", "config.yml")}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	cfg, st := getenv("XDG_CONFIG_HOME"), getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(cfg) {
		cfg = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(st) {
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
