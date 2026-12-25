package marketplace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"acp/internal/constants"
	"acp/internal/utils"
)

func autoUpdate(getenv func(string) string) error {
	dir := getenv(constants.ENV_CLAUDE_CONFIG_DIR)
	if dir == "" {
		home := getenv(constants.ENV_HOME)
		if home == "" {
			return nil
		}
		dir = filepath.Join(home, constants.CLAUDE_DIR)
	}
	path := filepath.Join(dir, constants.CLAUDE_SETTINGS_FILE)
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	out, changed, err := withAutoUpdate(b)
	if err != nil || !changed {
		return err
	}
	return utils.WriteThrough(path, out, 0o644)
}

func withAutoUpdate(settings []byte) ([]byte, bool, error) {
	root := map[string]any{}
	if len(bytes.TrimSpace(settings)) > 0 {
		if err := json.Unmarshal(settings, &root); err != nil {
			return nil, false, err
		}
	}
	markets, _ := root[constants.CLAUDE_SETTINGS_MARKETPLACES].(map[string]any)
	if markets == nil {
		markets = map[string]any{}
	}
	entry, _ := markets[constants.MARKETPLACE_NAME].(map[string]any)
	if entry == nil {
		entry = map[string]any{constants.CLAUDE_SETTINGS_SOURCE: map[string]any{
			constants.CLAUDE_SETTINGS_SOURCE: constants.CLAUDE_SOURCE_GITHUB,
			constants.CLAUDE_SETTINGS_REPO:   constants.MARKETPLACE_REPO,
		}}
	}
	if _, set := entry[constants.CLAUDE_SETTINGS_AUTO_UPDATE]; set {
		return nil, false, nil
	}
	entry[constants.CLAUDE_SETTINGS_AUTO_UPDATE] = true
	markets[constants.MARKETPLACE_NAME] = entry
	root[constants.CLAUDE_SETTINGS_MARKETPLACES] = markets
	out, err := json.MarshalIndent(root, "", "  ")
	return append(out, '\n'), true, err
}
