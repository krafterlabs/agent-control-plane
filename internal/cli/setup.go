package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/marketplace"
	"acp/internal/types"
)

func cmdSetup(ctx context.Context, args []string, io IO) (int, error) {
	o, err := parseSetup(args, io)
	if err != nil {
		return ExitUsage, err
	}
	l, err := setupLayout(&o, io)
	if err != nil {
		return ExitError, err
	}
	if !o.plan && !(o.rollback && o.dry) {
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
	}
	if o.rollback {
		return setupRollback(ctx, l, o, io)
	}
	return setupInstall(ctx, l, o, io)
}

func parseSetup(args []string, io IO) (setupOptions, error) {
	var o setupOptions
	fs := newFlags("setup", io)
	fs.BoolVar(&o.plan, "plan", false, "show what would change; write nothing")
	fs.BoolVar(&o.apply, "apply", false, "apply the plan")
	fs.BoolVar(&o.rollback, "rollback", false, "restore the previous (or --generation) state")
	fs.BoolVar(&o.dry, "dry-run", false, "with --rollback: only list what would change")
	fs.StringVar(&o.generation, "generation", "", "with --rollback: restore this generation (0 removes everything managed)")
	fs.StringVar(&o.home, "home", "", "install into this directory instead of $HOME (scratch)")
	fs.BoolVar(&o.global, "g", false, "install for every supported host in the home directory")
	fs.BoolVar(&o.global, "global", false, "same as -g")
	fs.StringVar(&o.binary, "binary", "", "executable to install (default: this one)")
	fs.BoolVar(&o.noMarketplace, "no-marketplace", false, "skip Claude plugin marketplace install (with -g --apply)")
	fs.BoolVar(&o.asJSON, "json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, usageError{"usage: acp setup -g [--plan|--rollback] | acp setup --home DIR --plan|--apply|--rollback"}
	}
	if o.global && o.home != "" {
		return o, usageError{"-g and --home cannot be used together"}
	}
	if o.global && !o.plan && !o.apply && !o.rollback {
		o.apply = true
	}
	modes := 0
	for _, b := range []bool{o.plan, o.apply, o.rollback} {
		if b {
			modes++
		}
	}
	if modes != 1 {
		return o, usageError{"choose exactly one of --plan, --apply, --rollback"}
	}
	return o, nil
}

func setupLayout(o *setupOptions, io IO) (install.Layout, error) {
	if o.global && io.Getenv(constants.ENV_ACP_INSTALL_HOME) != "" {
		o.home = io.Getenv(constants.ENV_ACP_INSTALL_HOME)
	}
	if o.home != "" {
		return scratchLayout(o.home), nil
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return install.Layout{}, setupHint(err)
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return install.Layout{}, setupHint(err)
	}
	if !o.plan && !o.dry && !o.global {
		return install.Layout{}, fmt.Errorf("refusing to modify the live home: use `acp setup -g` to install for every host, or `--home DIR` for a scratch directory")
	}
	return install.Layout{Home: h, StateDir: filepath.Join(paths.State, "install", "go")}, nil
}

func setupHint(err error) error {
	return fmt.Errorf("%w (hint: run with --dry-run to inspect pending changes)", err)
}

func setupRollback(ctx context.Context, l install.Layout, o setupOptions, io IO) (int, error) {
	var target *int
	if o.generation != "" {
		n, err := strconv.Atoi(o.generation)
		if err != nil || n < 0 {
			return ExitUsage, usageError{"bad --generation"}
		}
		target = &n
	}
	before, err := l.Status("")
	if err != nil {
		return ExitError, setupHint(err)
	}
	to := before.Generation - 1
	if target != nil {
		to = *target
	}
	did, err := l.Rollback(target, o.dry)
	if err == nil && to == 0 && o.global && o.home == "" {
		if o.dry {
			for _, line := range marketplace.RollbackDryLines() {
				fmt.Fprintf(io.Out, "%s\n", line)
			}
		} else {
			marketplace.Rollback(ctx, io.Err, false)
		}
	}
	if o.asJSON {
		printJSON(io, map[string]any{"mode": "rollback", "home": l.Home, "changed": did})
	} else {
		for _, d := range did {
			prefix := ""
			if o.dry {
				prefix = "dry-run "
			}
			fmt.Fprintf(io.Out, "%s%s\n", prefix, d)
		}
	}
	if err != nil {
		return ExitError, setupHint(err)
	}
	return ExitOK, nil
}

func setupInstall(ctx context.Context, l install.Layout, o setupOptions, io IO) (int, error) {
	items, err := setupItems(o, io)
	if err != nil {
		return ExitError, err
	}
	omitSkill := marketplace.Active(o.global, o.home != "", o.noMarketplace)
	var plugins types.MarketplaceSetup
	if o.global && o.apply {
		if plugins, omitSkill, err = setupMarketplace(ctx, l, o, io, omitSkill, items); err != nil {
			return ExitError, err
		}
	}
	wanted, err := items(omitSkill)
	if err != nil {
		return ExitError, err
	}
	var acts []install.Action
	if o.plan {
		acts, err = l.Plan(wanted)
	} else {
		acts, err = l.Apply(wanted, install.Options{Version: Version})
	}
	changed := printSetupActions(io, o, acts)
	if err == nil && o.global && o.apply {
		dashRestartAfterSetup(filepath.Join(l.Home, constants.INSTALL_BINARY_REL), slices.Contains(changed, constants.INSTALL_BINARY_REL), o.asJSON, io)
		if !o.asJSON {
			setupAskOnce(io)
		}
	}
	if o.global && o.plan {
		for _, line := range marketplace.PlanLines() {
			fmt.Fprintln(io.Out, line)
		}
	}
	if o.asJSON {
		mode := "apply"
		if o.plan {
			mode = "plan"
		}
		payload := map[string]any{"mode": mode, "home": l.Home, "changed": changed}
		if o.global && o.apply {
			payload["marketplace"] = plugins
		}
		printJSON(io, payload)
	}
	if err != nil {
		return ExitError, err
	}
	if o.plan && len(install.Conflicts(acts)) > 0 {
		return ExitError, nil
	}
	return ExitOK, nil
}

func setupMarketplace(ctx context.Context, l install.Layout, o setupOptions, io IO, active bool, items func(bool) ([]install.Item, error)) (types.MarketplaceSetup, bool, error) {
	var none types.MarketplaceSetup
	wanted, err := items(active)
	if err != nil {
		return none, false, err
	}
	if acts, err := l.Plan(wanted); err != nil || len(install.Conflicts(acts)) > 0 {
		return none, false, err
	}
	m := marketplace.Apply(ctx, io.Err, io.Getenv, o.noMarketplace, o.home != "")
	m.ClaudeSkill = constants.MARKETPLACE_CLAUDE_SKILL_EMBEDDED
	acpPlugin := constants.MARKETPLACE_PLUGINS[0]
	if !active {
		return m, false, nil
	}
	if marketplace.Installed(m, acpPlugin) {
		m.ClaudeSkill = constants.MARKETPLACE_CLAUDE_SKILL_PLUGIN
		return m, true, nil
	}
	w := fmt.Sprintf(constants.MARKETPLACE_WARN_ACP_FALLBACK_FMT, marketplace.ArgvLine(marketplace.InstallArgv(acpPlugin)))
	fmt.Fprintln(io.Err, w)
	m.Warnings = append(m.Warnings, w)
	return m, false, nil
}

func setupItems(o setupOptions, io IO) (func(omitClaudeSkill bool) ([]install.Item, error), error) {
	path := o.binary
	if path == "" {
		var err error
		if path, err = os.Executable(); err != nil {
			return nil, err
		}
	}
	exe, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var extra []install.Role
	var removed map[string]bool
	if paths, perr := app.ResolvePaths(io.Getenv); perr == nil {
		if extra, err = install.LoadRoles(paths.RolesDir()); err != nil {
			return nil, err
		}
		if removed, err = install.RemovedRoles(paths.RolesDir()); err != nil {
			return nil, err
		}
	}
	claudeDir := ""
	if o.home == "" {
		claudeDir = claudeInstallDir(io.Getenv)
	}
	return func(omitClaudeSkill bool) ([]install.Item, error) {
		return install.DesiredWithVersionOpts(exe, Version, install.DesiredOpts{OmitClaudeEmbeddedSkill: omitClaudeSkill, Removed: removed, ClaudeDir: claudeDir}, extra...)
	}, nil
}

func claudeInstallDir(getenv func(string) string) string {
	dir := getenv(constants.ENV_CLAUDE_CONFIG_DIR)
	home, err := os.UserHomeDir()
	if !filepath.IsAbs(dir) || err != nil || filepath.Clean(dir) == filepath.Join(home, constants.CLAUDE_DIR) {
		return ""
	}
	rest := ""
	for d := filepath.Clean(dir); ; d, rest = filepath.Dir(d), filepath.Join(filepath.Base(d), rest) {
		if real, err := filepath.EvalSymlinks(d); err == nil {
			return filepath.Join(real, rest)
		}
		if d == filepath.Dir(d) {
			return filepath.Clean(dir)
		}
	}
}

func printSetupActions(io IO, o setupOptions, acts []install.Action) []string {
	changed := []string{}
	for _, a := range acts {
		if a.Op == "noop" {
			continue
		}
		changed = append(changed, a.Rel)
		if o.asJSON {
			continue
		}
		label := a.Op
		if o.plan {
			label = "dry-run " + a.Op
		}
		if a.Reason != "" {
			fmt.Fprintf(io.Out, "%s %s (%s)\n", label, a.Rel, a.Reason)
		} else {
			fmt.Fprintf(io.Out, "%s %s\n", label, a.Rel)
		}
	}
	return changed
}
