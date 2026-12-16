package app

import (
	"context"
	"errors"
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
		return rootPaths(abs), nil
	}
	home := getenv(constants.ENV_HOME)
	if !filepath.IsAbs(home) {
		return Paths{}, fmt.Errorf("%s is not set to an absolute path and %s is not set", constants.ENV_HOME, constants.ENV_ACP_HOME)
	}
	root := filepath.Join(home, constants.HOME_DIR)
	if _, err := os.Lstat(root); err == nil {
		return rootPaths(root), nil
	}
	cfg, st := legacyDirs(getenv, home)
	if exists(cfg) || exists(st) {
		return Paths{State: st, Config: filepath.Join(cfg, constants.HOME_CONFIG_FILE)}, nil
	}
	return rootPaths(root), nil
}

func (p Paths) DBPath() string { return filepath.Join(p.State, constants.HOME_LEDGER_FILE) }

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

func rootPaths(root string) Paths {
	return Paths{State: root, Config: filepath.Join(root, constants.HOME_CONFIG_FILE)}
}

func legacyDirs(getenv Env, home string) (cfg, st string) {
	cfgBase, stBase := getenv(constants.ENV_XDG_CONFIG_HOME), getenv(constants.ENV_XDG_STATE_HOME)
	if !filepath.IsAbs(cfgBase) {
		cfgBase = filepath.Join(home, constants.HOME_LEGACY_CONFIG)
	}
	if !filepath.IsAbs(stBase) {
		stBase = filepath.Join(home, filepath.FromSlash(constants.HOME_LEGACY_STATE))
	}
	return filepath.Join(cfgBase, constants.HOME_LEGACY_NAME), filepath.Join(stBase, constants.HOME_LEGACY_NAME)
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return !errors.Is(err, os.ErrNotExist)
}
