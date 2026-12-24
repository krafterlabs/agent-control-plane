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
	"acp/internal/types"
)

func cmdSetup(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("setup", io)
	plan := fs.Bool("plan", false, "show what would change; write nothing")
	apply := fs.Bool("apply", false, "apply the plan")
	rollback := fs.Bool("rollback", false, "restore the previous (or --generation) state")
	dry := fs.Bool("dry-run", false, "with --rollback: only list what would change")
	gen := fs.String("generation", "", "with --rollback: restore this generation (0 removes everything managed)")
	home := fs.String("home", "", "install into this directory instead of $HOME (scratch)")
	global := fs.Bool("g", false, "install for every supported host in the home directory")
	fs.BoolVar(global, "global", false, "same as -g")
	bin := fs.String("binary", "", "executable to install (default: this one)")
	noMarketplace := fs.Bool("no-marketplace", false, "skip Claude plugin marketplace install (with -g --apply)")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp setup -g [--plan|--rollback] | acp setup --home DIR --plan|--apply|--rollback"}
	}
	if *global && *home != "" {
		return ExitUsage, usageError{"-g and --home cannot be used together"}
	}
	if *global && !*plan && !*apply && !*rollback {
		*apply = true
	}
	modes := 0
	for _, b := range []bool{*plan, *apply, *rollback} {
		if b {
			modes++
		}
	}
	if modes != 1 {
		return ExitUsage, usageError{"choose exactly one of --plan, --apply, --rollback"}
	}
	var l install.Layout
	if *global && io.Getenv(constants.ENV_ACP_INSTALL_HOME) != "" {
		*home = io.Getenv(constants.ENV_ACP_INSTALL_HOME)
	}
	if *home != "" {
		l = scratchLayout(*home)
	} else {
		h, err := os.UserHomeDir()
		if err != nil {
			return ExitError, fmt.Errorf("%w (hint: run with --dry-run to inspect pending changes)", err)
		}
		paths, err := app.ResolvePaths(io.Getenv)
		if err != nil {
			return ExitError, fmt.Errorf("%w (hint: run with --dry-run to inspect pending changes)", err)
		}
		l = install.Layout{Home: h, StateDir: filepath.Join(paths.State, "install", "go")}
		if !*plan && !*dry && !*global {
			return ExitError, fmt.Errorf("refusing to modify the live home: use `acp setup -g` to install for every host, or `--home DIR` for a scratch directory")
		}
	}

	if !*plan && !(*rollback && *dry) {
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
	}

	scratchHomeRollback := *home != ""
	if *rollback {
		var target *int
		if *gen != "" {
			n, err := strconv.Atoi(*gen)
			if err != nil || n < 0 {
				return ExitUsage, usageError{"bad --generation"}
			}
			target = &n
		}
		did, err := l.Rollback(target, *dry)
		if *global && !scratchHomeRollback {
			if *dry {
				for _, line := range marketplaceRollbackDryLines() {
					fmt.Fprintf(io.Out, "%s\n", line)
				}
			} else {
				marketplaceRollback(ctx, io, false)
			}
		}
		if *asJSON {
			printJSON(io, map[string]any{"mode": "rollback", "home": l.Home, "changed": did})
		} else {
			for _, d := range did {
				prefix := ""
				if *dry {
					prefix = "dry-run "
				}
				fmt.Fprintf(io.Out, "%s%s\n", prefix, d)
			}
		}
		if err != nil {
			return ExitError, fmt.Errorf("%w (hint: run with --dry-run to inspect pending changes)", err)
		}
		return ExitOK, nil
	}
	var exe []byte
	path := *bin
	if path == "" {
		var err error
		if path, err = os.Executable(); err != nil {
			return ExitError, err
		}
	}
	exe, err := os.ReadFile(path)
	if err != nil {
		return ExitError, err
	}
	var extra []install.Role
	var removed map[string]bool
	if paths, perr := app.ResolvePaths(io.Getenv); perr == nil {
		if extra, err = install.LoadRoles(paths.RolesDir()); err != nil {
			return ExitError, err
		}
		if removed, err = install.RemovedRoles(paths.RolesDir()); err != nil {
			return ExitError, err
		}
	}
	scratchHome := *home != ""
	marketplaceActive := setupMarketplaceActive(*global, scratchHome, *noMarketplace)
	items, err := install.DesiredWithVersionOpts(exe, Version, install.DesiredOpts{OmitClaudeEmbeddedSkill: marketplaceActive, Removed: removed}, extra...)
	if err != nil {
		return ExitError, err
	}
	var acts []install.Action
	if *plan {
		acts, err = l.Plan(items)
	} else {
		acts, err = l.Apply(items, install.Options{Version: Version})
	}
	changed := []string{}
	emitActs := func(acts []install.Action) {
		for _, a := range acts {
			if a.Op == "noop" {
				continue
			}
			changed = append(changed, a.Rel)
			if *asJSON {
				continue
			}
			label := a.Op
			if *plan {
				label = "dry-run " + a.Op
			}
			if a.Reason != "" {
				fmt.Fprintf(io.Out, "%s %s (%s)\n", label, a.Rel, a.Reason)
			} else {
				fmt.Fprintf(io.Out, "%s %s\n", label, a.Rel)
			}
		}
	}
	emitActs(acts)
	var marketplace types.MarketplaceSetup
	if err == nil && *global && *apply {
		marketplace = marketplaceApply(ctx, io, *noMarketplace, scratchHome)
		marketplace.ClaudeSkill = constants.MARKETPLACE_CLAUDE_SKILL_EMBEDDED
		if marketplaceActive && marketplaceInstalled(marketplace, constants.MARKETPLACE_PLUGINS[0]) {
			marketplace.ClaudeSkill = constants.MARKETPLACE_CLAUDE_SKILL_PLUGIN
		}
		if marketplaceActive && !marketplaceInstalled(marketplace, constants.MARKETPLACE_PLUGINS[0]) {
			acpPlugin := constants.MARKETPLACE_PLUGINS[0]
			w := fmt.Sprintf(constants.MARKETPLACE_WARN_ACP_FALLBACK_FMT, marketplaceArgvLine(marketplaceInstallArgv(acpPlugin)))
			fmt.Fprintln(io.Err, w)
			marketplace.Warnings = append(marketplace.Warnings, w)
			fullItems, ferr := install.DesiredWithVersionOpts(exe, Version, install.DesiredOpts{Removed: removed}, extra...)
			if ferr != nil {
				err = ferr
			} else {
				var acts2 []install.Action
				acts2, err = l.Apply(fullItems, install.Options{Version: Version})
				if err == nil {
					emitActs(acts2)
				}
			}
		}
		if marketplace.ClaudeSkill == "" {
			marketplace.ClaudeSkill = constants.MARKETPLACE_CLAUDE_SKILL_EMBEDDED
		}
	}
	if err == nil && *global && *apply {
		dashRestartAfterSetup(filepath.Join(l.Home, constants.INSTALL_BINARY_REL), slices.Contains(changed, constants.INSTALL_BINARY_REL), *asJSON, io)
		if !*asJSON {
			setupAskKeepAwake(io)
		}
	}
	if *global && *plan {
		marketplacePrintPlanTail(io)
	}
	if *asJSON {
		mode := "apply"
		if *plan {
			mode = "plan"
		}
		payload := map[string]any{"mode": mode, "home": l.Home, "changed": changed}
		if *global && *apply {
			payload["marketplace"] = marketplace
		}
		printJSON(io, payload)
	}
	if err != nil {
		return ExitError, err
	}
	if *plan && len(install.Conflicts(acts)) > 0 {
		return ExitError, nil
	}
	return ExitOK, nil
}
