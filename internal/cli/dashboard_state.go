package cli

import (
	"path/filepath"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashproc"
)

func dashCurrentBuild() string {
	return dashproc.BuildID(Version, dashboardPage())
}

func dashStateFilePath(getenv func(string) string) (string, error) {
	paths, err := app.ResolvePaths(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(paths.State, constants.DASHBOARD_STATE_FILE), nil
}
