package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"gopkg.in/yaml.v3"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/utils"
)

var editorTTY = isInputTerminal

func cmdConfig(ctx context.Context, args []string, io IO) (int, error) {
	if len(args) > 0 && isHelpFlag(args[0]) {
		fs := newFlags("config", io)
		fs.Bool("json", false, "JSON output (with show)")
		fs.Bool("effective", false, "include embedded defaults (with show)")
		fs.Bool("force", false, "overwrite existing config.yml (with init)")
		return ExitOK, parse(fs, io, args)
	}
	sub := "show"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	switch sub {
	case "path":
		fs := newFlags("config", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp config path"}
		}
		fmt.Fprintln(io.Out, paths.Config)
		return ExitOK, nil
	case "show":
		fs := newFlags("config", io)
		asJSON := fs.Bool("json", false, "JSON output")
		effective := fs.Bool("effective", false, "show merged defaults and user overrides")
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp config [show] [--effective] [--json]"}
		}
		return configShow(io, paths.Config, *effective, *asJSON)
	case "validate":
		fs := newFlags("config", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		target := paths.Config
		if fs.NArg() == 1 {
			target = fs.Arg(0)
		} else if fs.NArg() > 1 {
			return ExitUsage, usageError{"usage: acp config validate [FILE]"}
		}
		return configValidate(io, target)
	case "init":
		fs := newFlags("config", io)
		force := fs.Bool("force", false, "overwrite existing config.yml")
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp config init [--force]"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return configInit(io, paths.Config, *force)
	case "set":
		fs := newFlags("config", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 2 {
			return ExitUsage, usageError{"usage: acp config set KEY VALUE"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return configSet(io, paths.Config, fs.Arg(0), fs.Arg(1))
	case "unset":
		fs := newFlags("config", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 1 {
			return ExitUsage, usageError{"usage: acp config unset KEY"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return configUnset(io, paths.Config, fs.Arg(0))
	case "edit":
		fs := newFlags("config", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp config edit"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		if !editorTTY(io.In) {
			return ExitUsage, usageError{"acp config edit needs a terminal; use acp config set KEY VALUE"}
		}
		return configEdit(ctx, io, paths.Config)
	default:
		return ExitUsage, usageError{"usage: acp config [show|path|validate|init|set|unset|edit]"}
	}
}

func configShow(io IO, path string, effective, asJSON bool) (int, error) {
	if !effective {
		b, ok, err := config.ReadOrEmpty(path)
		if err != nil {
			return ExitError, err
		}
		if !ok {
			b = config.DefaultYAML()
		}
		if asJSON {
			var obj any
			if err := yaml.Unmarshal(b, &obj); err != nil {
				return ExitError, err
			}
			printJSON(io, obj)
			return ExitOK, nil
		}
		fmt.Fprint(io.Out, string(b))
		if len(b) > 0 && b[len(b)-1] != '\n' {
			fmt.Fprintln(io.Out)
		}
		return ExitOK, nil
	}
	r, err := config.Load(path)
	if err != nil {
		return ExitError, err
	}
	yb, err := r.EffectiveYAML()
	if err != nil {
		return ExitError, err
	}
	if asJSON {
		var obj any
		if err := yaml.Unmarshal(yb, &obj); err != nil {
			return ExitError, err
		}
		printJSON(io, obj)
		return ExitOK, nil
	}
	fmt.Fprint(io.Out, string(yb))
	return ExitOK, nil
}

func configValidate(io IO, path string) (int, error) {
	b, ok, err := config.ReadOrEmpty(path)
	if err != nil {
		return ExitError, err
	}
	src := path
	var r *config.Ruleset
	if !ok {
		src = "embedded defaults"
		r, err = config.Defaults()
	} else {
		r, err = config.Parse(b)
	}
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "valid, generation %s (%s)\n", r.Generation(), src)
	return ExitOK, nil
}

func checkRoles(io IO, data []byte) error {
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return err
	}
	return app.CheckRoles(paths, data)
}

func configInit(io IO, path string, force bool) (int, error) {
	unlock, err := lockConfig(path)
	if err != nil {
		return ExitError, err
	}
	defer unlock()
	if _, ok, err := config.ReadOrEmpty(path); err != nil {
		return ExitError, err
	} else if ok && !force {
		return ExitError, fmt.Errorf("%s already exists (pass --force to overwrite)", path)
	}
	if err := utils.WriteThrough(path, config.DefaultYAML(), 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "wrote %s\n", path)
	return ExitOK, nil
}

func configSet(io IO, path, key, rawVal string) (int, error) {
	unlock, err := lockConfig(path)
	if err != nil {
		return ExitError, err
	}
	defer unlock()
	b, _, err := config.ReadOrEmpty(path)
	if err != nil {
		return ExitError, err
	}
	next, err := config.SetKey(b, key, rawVal)
	if err != nil {
		return ExitError, err
	}
	if err := checkRoles(io, next); err != nil {
		return ExitError, err
	}
	if err := utils.WriteThrough(path, next, 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "updated %s (%s)\n", path, key)
	return ExitOK, nil
}

func configUnset(io IO, path, key string) (int, error) {
	unlock, err := lockConfig(path)
	if err != nil {
		return ExitError, err
	}
	defer unlock()
	b, _, err := config.ReadOrEmpty(path)
	if err != nil {
		return ExitError, err
	}
	next, err := config.UnsetKey(b, key)
	if err != nil {
		return ExitError, err
	}
	if err := checkRoles(io, next); err != nil {
		return ExitError, err
	}
	if err := utils.WriteThrough(path, next, 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "updated %s (%s removed)\n", path, key)
	return ExitOK, nil
}

func configEdit(ctx context.Context, io IO, path string) (int, error) {
	b, ok, err := config.ReadOrEmpty(path)
	if err != nil {
		return ExitError, err
	}
	if !ok {
		b = config.DefaultYAML()
	}
	edited, err := editInEditor(ctx, io, ".yml", b, func(cand []byte) error { return checkRoles(io, cand) })
	if err != nil {
		return ExitError, err
	}
	if err := utils.WriteThrough(path, edited, 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "saved %s\n", path)
	return ExitOK, nil
}

func lockConfig(path string) (func(), error) {
	return utils.WaitLockFile(path + constants.LOCK_FILE_SUFFIX)
}

func editInEditor(ctx context.Context, io IO, ext string, seed []byte, validate func([]byte) error) ([]byte, error) {
	ed := strings.TrimSpace(io.Getenv("VISUAL"))
	if ed == "" {
		ed = strings.TrimSpace(io.Getenv("EDITOR"))
	}
	if ed == "" {
		ed = "vi"
	}
	parts := strings.Fields(ed)
	if len(parts) == 0 {
		return nil, errors.New("empty editor command")
	}
	tmp, err := os.CreateTemp("", "acp-edit-*"+ext)
	if err != nil {
		return nil, err
	}
	name := tmp.Name()
	keep := false
	defer func() {
		if !keep {
			os.Remove(name)
		}
	}()
	if _, err := tmp.Write(seed); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, parts[0], append(parts[1:], name)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = io.In, io.Out, io.Err
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	edited, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if err := validate(edited); err != nil {
		keep = true
		return nil, fmt.Errorf("%w (your edit is kept in %s)", err, name)
	}
	return edited, nil
}
