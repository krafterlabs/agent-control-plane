package marketplace

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

var (
	Exec     = run
	LookPath = exec.LookPath
)

func Active(global, scratchHome, noMarketplace bool) bool {
	if !global || scratchHome || noMarketplace {
		return false
	}
	_, err := LookPath(constants.CLAUDE_BIN)
	return err == nil
}

func Installed(st types.MarketplaceSetup, plugin string) bool {
	for _, p := range st.Installed {
		if p == plugin {
			return true
		}
	}
	return false
}

func AddArgv() []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_MARKETPLACE,
		constants.CLAUDE_PLUGIN_MARKETPLACE_ADD,
		constants.MARKETPLACE_REPO,
	}
}

func InstallArgv(plugin string) []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_INSTALL,
		PluginRef(plugin),
	}
}

func UninstallArgv(plugin string) []string {
	return []string{
		constants.CLAUDE_BIN,
		constants.CLAUDE_PLUGIN,
		constants.CLAUDE_PLUGIN_UNINSTALL,
		PluginRef(plugin),
	}
}

func PluginRef(plugin string) string {
	return plugin + "@" + constants.MARKETPLACE_NAME
}

func ArgvLine(argv []string) string {
	return strings.Join(argv, " ")
}

func PlanLines() []string {
	out := []string{wouldRunLine(AddArgv())}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		out = append(out, wouldRunLine(InstallArgv(p)))
	}
	return out
}

func Rollback(ctx context.Context, errw io.Writer, dry bool) types.MarketplaceSetup {
	st := descriptor()
	if dry {
		return st
	}
	if _, err := LookPath(constants.CLAUDE_BIN); err != nil {
		argv := UninstallArgv(constants.MARKETPLACE_PLUGINS[0])
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_MISSING_FMT, ArgvLine(argv))
		fmt.Fprintln(errw, w)
		st.Warnings = append(st.Warnings, w)
		return st
	}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		argv := UninstallArgv(p)
		code, _, _, runErr := Exec(ctx, argv)
		if runErr != nil || code != 0 {
			w := fmt.Sprintf(constants.MARKETPLACE_WARN_UNINSTALL_FMT, p, ArgvLine(argv))
			fmt.Fprintln(errw, w)
			st.Warnings = append(st.Warnings, w)
		}
	}
	return st
}

func RollbackDryLines() []string {
	var out []string
	for _, p := range constants.MARKETPLACE_PLUGINS {
		out = append(out, wouldRunLine(UninstallArgv(p)))
	}
	return out
}

func Apply(ctx context.Context, errw io.Writer, getenv func(string) string, skipped, scratch bool) types.MarketplaceSetup {
	st := descriptor()
	if skipped {
		st.Skipped = true
		return st
	}
	if scratch {
		return st
	}
	if _, err := LookPath(constants.CLAUDE_BIN); err != nil {
		argv := InstallArgv(constants.MARKETPLACE_PLUGINS[0])
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_MISSING_FMT, ArgvLine(argv))
		fmt.Fprintln(errw, w)
		st.Warnings = append(st.Warnings, w)
		return st
	}
	addArgv := AddArgv()
	if code, _, _, runErr := Exec(ctx, addArgv); runErr != nil || code != 0 {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_ADD_FMT, ArgvLine(addArgv))
		fmt.Fprintln(errw, w)
		st.Warnings = append(st.Warnings, w)
	}
	refresh(ctx, errw, &st, constants.MARKETPLACE_NAME, sourceUpdateArgv())
	if err := autoUpdate(getenv); err != nil {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_AUTO_UPDATE_FMT, err, constants.MARKETPLACE_NAME)
		fmt.Fprintln(errw, w)
		st.Warnings = append(st.Warnings, w)
	}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		argv := InstallArgv(p)
		code, _, _, runErr := Exec(ctx, argv)
		if runErr != nil || code != 0 {
			w := fmt.Sprintf(constants.MARKETPLACE_WARN_INSTALL_FMT, p, ArgvLine(argv))
			fmt.Fprintln(errw, w)
			st.Warnings = append(st.Warnings, w)
			continue
		}
		st.Installed = append(st.Installed, p)
		refresh(ctx, errw, &st, p, pluginUpdateArgv(p))
	}
	return st
}

func descriptor() types.MarketplaceSetup {
	return types.MarketplaceSetup{
		Repo:    constants.MARKETPLACE_REPO,
		Plugins: append([]string(nil), constants.MARKETPLACE_PLUGINS...),
	}
}

func wouldRunLine(argv []string) string {
	return constants.MARKETPLACE_WOULD_RUN_PREFIX + ArgvLine(argv)
}

func refresh(ctx context.Context, errw io.Writer, st *types.MarketplaceSetup, name string, argv []string) {
	if code, _, _, runErr := Exec(ctx, argv); runErr != nil || code != 0 {
		w := fmt.Sprintf(constants.MARKETPLACE_WARN_UPDATE_FMT, name, ArgvLine(argv))
		fmt.Fprintln(errw, w)
		st.Warnings = append(st.Warnings, w)
	}
}

func sourceUpdateArgv() []string {
	return []string{constants.CLAUDE_BIN, constants.CLAUDE_PLUGIN, constants.CLAUDE_PLUGIN_MARKETPLACE, constants.CLAUDE_PLUGIN_UPDATE, constants.MARKETPLACE_NAME}
}

func pluginUpdateArgv(plugin string) []string {
	return []string{constants.CLAUDE_BIN, constants.CLAUDE_PLUGIN, constants.CLAUDE_PLUGIN_UPDATE, PluginRef(plugin)}
}
