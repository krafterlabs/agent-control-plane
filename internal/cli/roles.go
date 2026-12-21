package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/install"
	"acp/internal/utils"
)

func cmdRoles(ctx context.Context, args []string, io IO) (int, error) {
	if len(args) > 0 && isHelpFlag(args[0]) {
		fs := newFlags("roles", io)
		fs.Bool("json", false, "JSON output (with list)")
		fs.String("access", "read", "role access: read or write (with add)")
		fs.String("description", "", "one-line description (with add)")
		fs.String("body", "", "role instructions body (with add)")
		fs.Bool("force", false, "overwrite existing role file (with add)")
		return ExitOK, parse(fs, io, args)
	}
	sub := "list"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	dir := paths.RolesDir()
	switch sub {
	case "path":
		fs := newFlags("roles", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp roles path"}
		}
		fmt.Fprintln(io.Out, dir)
		return ExitOK, nil
	case "list":
		fs := newFlags("roles", io)
		asJSON := fs.Bool("json", false, "JSON output")
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() > 0 {
			return ExitUsage, usageError{"usage: acp roles [list] [--json]"}
		}
		return rolesList(io, dir, *asJSON)
	case "add":
		fs := newFlags("roles", io)
		access := fs.String("access", "read", "role access: read or write")
		desc := fs.String("description", "", "one-line description")
		body := fs.String("body", "", "role instructions body")
		force := fs.Bool("force", false, "overwrite existing role file")
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 1 {
			return ExitUsage, usageError{"usage: acp roles add NAME [--access read|write] --description TEXT --body TEXT"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return rolesAdd(io, dir, fs.Arg(0), *desc, *access, *body, *force)
	case "edit":
		fs := newFlags("roles", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 1 {
			return ExitUsage, usageError{"usage: acp roles edit NAME"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		if !editorTTY(io.In) {
			return ExitUsage, usageError{"acp roles edit needs a terminal; use acp roles add NAME --force with --access, --description and --body"}
		}
		return rolesEdit(ctx, io, dir, fs.Arg(0))
	default:
		return ExitUsage, usageError{"usage: acp roles [list|path|add|edit]"}
	}
}

func rolesList(io IO, dir string, asJSON bool) (int, error) {
	extra, err := install.LoadRoles(dir)
	if err != nil {
		return ExitError, err
	}
	custom := map[string]bool{}
	for _, r := range extra {
		custom[r.Name] = true
	}
	all, err := install.Roles(extra...)
	if err != nil {
		return ExitError, err
	}
	if asJSON {
		out := make([]map[string]any, 0, len(all))
		for _, r := range all {
			out = append(out, map[string]any{"name": r.Name, "access": roleAccess(r), "source": roleSource(custom, r), "description": r.Description})
		}
		printJSON(io, out)
		return ExitOK, nil
	}
	for _, r := range all {
		fmt.Fprintf(io.Out, "%-14s %-6s %-9s %s\n", r.Name, roleAccess(r), roleSource(custom, r), utils.Safe(r.Description))
	}
	return ExitOK, nil
}

func rolesAdd(io IO, dir, name, desc, access, body string, force bool) (int, error) {
	b, err := install.FormatRole(name, desc, access, body)
	if err != nil {
		return ExitUsage, usageError{err.Error()}
	}
	dest := filepath.Join(dir, name+".md")
	if _, err := os.Stat(dest); err == nil && !force {
		return ExitError, fmt.Errorf("%s already exists (pass --force to overwrite)", dest)
	}
	if err := utils.WriteFileAtomic(dest, b, 0o600, 0o700); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "wrote %s\n", dest)
	return ExitOK, nil
}

func rolesEdit(ctx context.Context, io IO, dir, name string) (int, error) {
	if !install.ValidRoleName(name) {
		return ExitUsage, usageError{"role name must be lowercase letters, digits and dashes"}
	}
	dest := filepath.Join(dir, name+".md")
	seed, ok, err := config.ReadOrEmpty(dest)
	if err != nil {
		return ExitError, err
	}
	if !ok {
		if seed, ok = install.BuiltinRoleSource(name); !ok {
			seed = []byte(fmt.Sprintf("---\nname: %s\ndescription: Describe this role.\naccess: read\n---\n\nRole instructions.\n", name))
		}
	}
	edited, err := editInEditor(ctx, io, ".md", seed, func(cand []byte) error {
		_, err := install.ParseRole(name+".md", cand)
		return err
	})
	if err != nil {
		return ExitError, err
	}
	if err := utils.WriteFileAtomic(dest, edited, 0o600, 0o700); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "saved %s\n", dest)
	return ExitOK, nil
}

func roleAccess(r install.Role) string {
	if r.ReadOnly {
		return "read"
	}
	return "write"
}

func roleSource(custom map[string]bool, r install.Role) string {
	if custom[r.Name] {
		return "custom"
	}
	return "built-in"
}
