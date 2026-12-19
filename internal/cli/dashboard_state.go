package cli

import (
	"encoding/json"
	"os"
	"path/filepath"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

func dashStateFilePath(getenv func(string) string) (string, error) {
	paths, err := app.ResolvePaths(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(paths.State, constants.DASHBOARD_STATE_FILE), nil
}

func dashLoadState(path string) (types.DashboardState, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return types.DashboardState{}, false, nil
		}
		return types.DashboardState{}, false, err
	}
	var st types.DashboardState
	if err := json.Unmarshal(b, &st); err != nil {
		return types.DashboardState{}, false, err
	}
	return st, true, nil
}

func dashSaveState(path string, st types.DashboardState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(path, b, 0o600, 0o700)
}

func dashDropStateIfMine(path string, pid int) {
	st, ok, err := dashLoadState(path)
	if err != nil || !ok || st.PID != pid {
		return
	}
	_ = os.Remove(path)
}
