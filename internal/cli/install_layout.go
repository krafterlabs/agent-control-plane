package cli

import (
	"os"
	"path/filepath"

	"acp/internal/constants"
	"acp/internal/install"
)

func resolveLayout(getenv func(string) string, stateDir string) (install.Layout, error) {
	if h := getenv(constants.ENV_ACP_INSTALL_HOME); h != "" {
		return scratchLayout(h), nil
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return install.Layout{}, err
	}
	return install.Layout{Home: h, StateDir: filepath.Join(stateDir, "install", "go")}, nil
}

func scratchLayout(home string) install.Layout {
	dir := filepath.Join(home, constants.HOME_DIR, "install", "go")
	old := filepath.Join(home, filepath.FromSlash(constants.HOME_LEGACY_STATE), constants.HOME_LEGACY_NAME, "install", "go")
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		if _, err := os.Lstat(old); err == nil {
			dir = old
		}
	}
	return install.Layout{Home: home, StateDir: dir}
}
