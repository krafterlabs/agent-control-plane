package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

var (
	setupExecRunner     setupExecFunc     = realSetupExecRunner
	setupClaudeLookPath setupLookPathFunc = exec.LookPath
)

func setupMarketplaceActive(global, scratchHome, noMarketplace bool) bool {
	if !global || scratchHome || noMarketplace {
		return false
	}
	_, err := setupClaudeLookPath(constants.CLAUDE_BIN)
	return err == nil
}

func marketplaceInstalled(st types.MarketplaceSetup, plugin string) bool {
	for _, p := range st.Installed {
		if p == plugin {
			return true
		}
	}
	return false
}

func marketplaceDescriptor() types.MarketplaceSetup {
	return types.MarketplaceSetup{
		Repo:    constants.MARKETPLACE_REPO,
		Plugins: append([]string(nil), constants.MARKETPLACE_PLUGINS...),
	}
}

func marketplaceAddArgv() []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_MARKETPLACE,
		constants.CLAUDE_PLUGIN_MARKETPLACE_ADD,
		constants.MARKETPLACE_REPO,
	}
}

func marketplaceInstallArgv(plugin string) []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_INSTALL,
		marketplacePluginRef(plugin),
	}
}

func marketplaceUninstallArgv(plugin string) []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_UNINSTALL,
		marketplacePluginRef(plugin),
	}
}

func marketplacePluginRef(plugin string) string {
	return plugin + "@" + constants.MARKETPLACE_NAME
}

func marketplaceArgvLine(argv []string) string {
	return strings.Join(argv, " ")
}

func marketplaceWouldRunLine(argv []string) string {
	return constants.MARKETPLACE_WOULD_RUN_PREFIX + marketplaceArgvLine(argv)
}

func marketplacePlanTail() []string {
	out := []string{marketplaceWouldRunLine(marketplaceAddArgv())}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		out = append(out, marketplaceWouldRunLine(marketplaceInstallArgv(p)))
	}
	return out
}

func marketplacePrintPlanTail(io IO) {
	for _, line := range marketplacePlanTail() {
		fmt.Fprintf(io.Out, "%s\n", line)
	}
}

func marketplaceRollback(ctx context.Context, io IO, dry bool) types.MarketplaceSetup {
	st := marketplaceDescriptor()
	if dry {
		return st
	}
	if _, err := setupClaudeLookPath(constants.CLAUDE_BIN); err != nil {
		argv := marketplaceUninstallArgv(constants.MARKETPLACE_PLUGINS[0])
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_MISSING_FMT, marketplaceArgvLine(argv))
		fmt.Fprintln(io.Err, w)
		st.Warnings = append(st.Warnings, w)
		return st
	}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		argv := marketplaceUninstallArgv(p)
		code, _, _, runErr := setupExecRunner(ctx, argv)
		if runErr != nil || code != 0 {
			w := fmt.Sprintf(constants.MARKETPLACE_WARN_UNINSTALL_FMT, p, marketplaceArgvLine(argv))
			fmt.Fprintln(io.Err, w)
			st.Warnings = append(st.Warnings, w)
		}
	}
	return st
}

func marketplaceRollbackDryLines() []string {
	var out []string
	for _, p := range constants.MARKETPLACE_PLUGINS {
		out = append(out, marketplaceWouldRunLine(marketplaceUninstallArgv(p)))
	}
	return out
}

func marketplaceApply(ctx context.Context, io IO, skipped bool, scratch bool) types.MarketplaceSetup {
	st := marketplaceDescriptor()
	if skipped {
		st.Skipped = true
		return st
	}
	if scratch {
		return st
	}
	if _, err := setupClaudeLookPath(constants.CLAUDE_BIN); err != nil {
		argv := marketplaceInstallArgv(constants.MARKETPLACE_PLUGINS[0])
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_MISSING_FMT, marketplaceArgvLine(argv))
		fmt.Fprintln(io.Err, w)
		st.Warnings = append(st.Warnings, w)
		return st
	}
	addArgv := marketplaceAddArgv()
	if code, _, _, runErr := setupExecRunner(ctx, addArgv); runErr != nil || code != 0 {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_ADD_FMT, marketplaceArgvLine(addArgv))
		fmt.Fprintln(io.Err, w)
		st.Warnings = append(st.Warnings, w)
	}
	marketplaceRefresh(ctx, io, &st, constants.MARKETPLACE_NAME, marketplaceSourceUpdateArgv())
	if err := marketplaceAutoUpdate(io.Getenv); err != nil {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_AUTO_UPDATE_FMT, err, constants.MARKETPLACE_NAME)
		fmt.Fprintln(io.Err, w)
		st.Warnings = append(st.Warnings, w)
	}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		argv := marketplaceInstallArgv(p)
		code, _, _, runErr := setupExecRunner(ctx, argv)
		if runErr != nil || code != 0 {
			w := fmt.Sprintf(constants.MARKETPLACE_WARN_INSTALL_FMT, p, marketplaceArgvLine(argv))
			fmt.Fprintln(io.Err, w)
			st.Warnings = append(st.Warnings, w)
			continue
		}
		st.Installed = append(st.Installed, p)
		marketplaceRefresh(ctx, io, &st, p, marketplacePluginUpdateArgv(p))
	}
	return st
}

func marketplaceRefresh(ctx context.Context, io IO, st *types.MarketplaceSetup, name string, argv []string) {
	if code, _, _, runErr := setupExecRunner(ctx, argv); runErr != nil || code != 0 {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_UPDATE_FMT, name, marketplaceArgvLine(argv))
		fmt.Fprintln(io.Err, w)
		st.Warnings = append(st.Warnings, w)
	}
}

func marketplaceAutoUpdate(getenv func(string) string) error {
	dir := getenv(constants.ENV_CLAUDE_CONFIG_DIR)
	if dir == "" {
		home := getenv(constants.ENV_HOME)
		if home == "" {
			return nil
		}
		dir = filepath.Join(home, constants.CLAUDE_DIR)
	}
	path := filepath.Join(dir, constants.CLAUDE_SETTINGS_FILE)
	mode := fs.FileMode(0o644)
	fi, err := os.Stat(path)
	if err == nil {
		mode = fi.Mode().Perm()
	}
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	out, changed, err := withMarketplaceAutoUpdate(b)
	if err != nil || !changed {
		return err
	}
	return utils.WriteFileAtomic(path, out, mode, 0o755)
}

func withMarketplaceAutoUpdate(settings []byte) ([]byte, bool, error) {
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

func marketplaceSourceUpdateArgv() []string {
	return []string{constants.CLAUDE_BIN, constants.CLAUDE_PLUGIN, constants.CLAUDE_PLUGIN_MARKETPLACE, constants.CLAUDE_PLUGIN_UPDATE, constants.MARKETPLACE_NAME}
}

func marketplacePluginUpdateArgv(plugin string) []string {
	return []string{constants.CLAUDE_BIN, constants.CLAUDE_PLUGIN, constants.CLAUDE_PLUGIN_UPDATE, marketplacePluginRef(plugin)}
}

func realSetupExecRunner(ctx context.Context, argv []string) (int, string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.MARKETPLACE_CMD_TIMEOUT)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String(), nil
	}
	if ctx.Err() != nil {
		return -1, stdout.String(), stderr.String(), ctx.Err()
	}
	var code int
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
		return code, stdout.String(), stderr.String(), nil
	}
	return -1, stdout.String(), stderr.String(), err
}
