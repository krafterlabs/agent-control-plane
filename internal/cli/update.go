package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/types"
	upd "acp/internal/update"
)

var updateRunSetup = func(bin string, asJSON bool, io IO) error {
	cmd := exec.Command(bin, "setup", "-g")
	cmd.Stdout, cmd.Stderr = io.Out, io.Err
	if asJSON {
		cmd.Stdout = io.Err
	}
	return cmd.Run()
}

func cmdUpdate(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("update", io)
	check := fs.Bool("check", false, "check for a newer release without writing")
	force := fs.Bool("force", false, "replace binary even when workers are running")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp update [--check] [--force] [--json]"}
	}
	opt := types.UpdateOptions{
		LatestURL: io.Getenv(constants.ENV_ACP_UPDATE_LATEST_URL),
		BaseURL:   io.Getenv(constants.ENV_ACP_UPDATE_BASE_URL),
	}
	if *check {
		res, err := upd.Check(ctx, Version, opt)
		if err != nil {
			return ExitError, err
		}
		if res.Latest != "" {
			if paths, perr := app.ResolvePaths(io.Getenv); perr == nil {
				_ = upd.WriteCache(paths.State, types.UpdateCache{Latest: res.Latest})
			}
		}
		if *asJSON {
			printJSON(io, res)
			return ExitOK, nil
		}
		switch {
		case res.Skipped != "":
			fmt.Fprintf(io.Out, "%s (skipped: %s)\n", res.Current, res.Skipped)
		case res.Newer:
			fmt.Fprintf(io.Out, "%s -> %s available\n", res.Current, res.Latest)
		default:
			fmt.Fprintf(io.Out, "%s is up to date (%s)\n", res.Current, res.Latest)
		}
		return ExitOK, nil
	}
	if err := refuseManagedWorker(ctx, io); err != nil {
		return ExitError, err
	}
	if !*force {
		a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
		if err != nil {
			return ExitError, err
		}
		defer a.Close()
		if a.Store != nil {
			var live int
			if err := a.Store.View(ctx, func(tx *store.Tx) error {
				ts, err := tx.List(task.Reserved, task.Running, task.Reported, task.Uncertain)
				live = len(ts)
				return err
			}); err != nil {
				return ExitError, err
			}
			if live > 0 {
				return ExitError, fmt.Errorf("update refused: %d live ticket(s) running (pass --force to replace anyway)", live)
			}
		}
	}
	if prefix := brewPrefix(); prefix != "" {
		return updateWithBrew(prefix, *asJSON, io)
	}
	exe, err := os.Executable()
	if err != nil {
		return ExitError, err
	}
	if override := io.Getenv(constants.ENV_ACP_UPDATE_BIN); override != "" {
		exe = override
	}
	res, err := upd.Apply(ctx, Version, exe, opt)
	if err != nil {
		return ExitError, err
	}
	if res.Backup != "" && installedBySetup(io) {
		if err := updateRunSetup(res.Path, *asJSON, io); err != nil {
			fmt.Fprintf(io.Err, constants.UPDATE_WARN_SETUP_FMT+"\n", err)
		}
	}
	if *asJSON {
		printJSON(io, res)
		return ExitOK, nil
	}
	if res.Backup == "" {
		fmt.Fprintf(io.Out, "%s is up to date (%s)\n", res.From, res.To)
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "updated %s: %s -> %s (backup %s)\n", res.Path, res.From, res.To, res.Backup)
	return ExitOK, nil
}

func installedBySetup(io IO) bool {
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return false
	}
	l, err := resolveLayout(io.Getenv, paths.State)
	if err != nil {
		return false
	}
	info, err := l.Status("")
	return err == nil && info.Generation > 0
}
