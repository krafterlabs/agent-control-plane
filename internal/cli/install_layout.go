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
	return install.Layout{Home: home, StateDir: filepath.Join(home, ".local", "state", "acp", "install", "go")}
}
