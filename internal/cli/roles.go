package cli

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/constants"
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
	case "show":
		fs := newFlags("roles", io)
		asJSON := fs.Bool("json", false, "JSON output")
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 1 {
			return ExitUsage, usageError{"usage: acp roles show NAME [--json]"}
		}
		return rolesShow(ctx, io, dir, fs.Arg(0), *asJSON)
	case "remove", "restore":
		fs := newFlags("roles", io)
		if err := parse(fs, io, rest); err != nil {
			return ExitUsage, err
		}
		if fs.NArg() != 1 || !install.ValidRoleName(fs.Arg(0)) {
			return ExitUsage, usageError{"usage: acp roles " + sub + " NAME"}
		}
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return rolesToggle(io, dir, fs.Arg(0), sub == "remove")
	default:
		return ExitUsage, usageError{"usage: acp roles [list|path|show|add|edit|remove|restore]"}
	}
}

func rolesList(io IO, dir string, asJSON bool) (int, error) {
	removed, err := install.RemovedRoles(dir)
	if err != nil {
		return ExitError, err
	}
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
			if removed[r.Name] {
				continue
			}
			out = append(out, map[string]any{"name": r.Name, "access": roleAccess(r), "source": roleSource(custom, r), "description": r.Description})
		}
		printJSON(io, out)
		return ExitOK, nil
	}
	var gone []string
	for _, r := range all {
		if removed[r.Name] {
			gone = append(gone, r.Name)
			continue
		}
		fmt.Fprintf(io.Out, "%-14s %-6s %-9s %s\n", r.Name, roleAccess(r), roleSource(custom, r), utils.Safe(r.Description))
	}
	if len(gone) > 0 {
		fmt.Fprintf(io.Out, "removed: %s (acp roles restore NAME)\n", strings.Join(gone, ", "))
	}
	return ExitOK, nil
}

func rolesAdd(io IO, dir, name, desc, access, body string, force bool) (int, error) {
	b, err := install.FormatRole(name, desc, access, body)
	if err != nil {
		return ExitUsage, usageError{err.Error()}
	}
	if err := refuseRemoved(dir, name); err != nil {
		return ExitError, err
	}
	dest := filepath.Join(dir, name+".md")
	if _, err := os.Stat(dest); err == nil && !force {
		return ExitError, fmt.Errorf("%s already exists (pass --force to overwrite)", dest)
	}
	if err := utils.WriteThrough(dest, b, 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "wrote %s\n", dest)
	return ExitOK, nil
}

func rolesEdit(ctx context.Context, io IO, dir, name string) (int, error) {
	if !install.ValidRoleName(name) {
		return ExitUsage, usageError{"role name must be lowercase letters, digits and dashes"}
	}
	if err := refuseRemoved(dir, name); err != nil {
		return ExitError, err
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
	if err := utils.WriteThrough(dest, edited, 0o600); err != nil {
		return ExitError, err
	}
	fmt.Fprintf(io.Out, "saved %s\n", dest)
	return ExitOK, nil
}

func rolesToggle(io IO, dir, name string, remove bool) (int, error) {
	_, _, err := findRole(dir, name)
	if err != nil {
		return ExitError, err
	}
	removed, err := install.RemovedRoles(dir)
	if err != nil {
		return ExitError, err
	}
	marker := filepath.Join(dir, name+constants.ROLE_REMOVED_EXT)
	switch {
	case remove && removed[name]:
		return ExitError, fmt.Errorf("role %q is already removed", name)
	case !remove && !removed[name]:
		return ExitError, fmt.Errorf("role %q is not removed", name)
	case remove:
		err = utils.WriteThrough(marker, nil, 0o600)
	default:
		err = os.Remove(marker)
	}
	if err != nil {
		return ExitError, err
	}
	verb := "restored"
	if remove {
		verb = "removed"
	}
	fmt.Fprintf(io.Out, "%s %s; run acp setup -g to update the installed agents\n", verb, name)
	return ExitOK, nil
}

func rolesShow(ctx context.Context, io IO, dir, name string, asJSON bool) (int, error) {
	role, source, err := findRole(dir, name)
	if err != nil {
		return ExitError, err
	}
	removed, err := install.RemovedRoles(dir)
	if err != nil {
		return ExitError, err
	}
	out := roleDetail{Name: name, Access: roleAccess(role), Source: source, Removed: removed[name], Description: role.Description, Body: role.Body}
	if !out.Removed {
		a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
		if err != nil {
			return ExitError, err
		}
		defer a.Close()
		picks, err := a.Sched.Picks(ctx, name)
		if err != nil {
			return ExitError, err
		}
		out.Routes, _ = a.Rules.RouteFor(name)
		out.Models, out.Now = map[string]string{}, map[string]string{}
		for band, ex := range picks {
			out.Now[band] = ex.Chosen
			for _, c := range ex.Candidates {
				out.Models[c.Profile] = modelName(a.Rules, c.Profile)
			}
		}
	}
	if asJSON {
		printJSON(io, out)
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "%s (%s, %s)\n%s\n", out.Name, out.Access, out.Source, utils.Safe(out.Description))
	if out.Removed {
		fmt.Fprintf(io.Out, "removed; run acp roles restore %s\n", name)
	}
	for _, band := range slices.Sorted(maps.Keys(out.Routes)) {
		var list []string
		for _, p := range out.Routes[band] {
			list = append(list, p+" ("+out.Models[p]+")")
		}
		now := out.Now[band]
		if now == "" {
			now = "queued, none eligible"
		}
		fmt.Fprintf(io.Out, "%s: %s; now %s\n", band, utils.Safe(strings.Join(list, ", ")), utils.Safe(now))
	}
	fmt.Fprintln(io.Out)
	for _, line := range strings.Split(out.Body, "\n") {
		fmt.Fprintln(io.Out, utils.Safe(line))
	}
	return ExitOK, nil
}

func modelName(rules *config.Ruleset, profile string) string {
	p := rules.Profiles[profile]
	model := p.Model
	if p.ModelRef != "" {
		model = rules.Models[p.ModelRef]
	}
	if model == "" {
		return p.Provider
	}
	return p.Provider + " " + model
}

func findRole(dir, name string) (install.Role, string, error) {
	extra, err := install.LoadRoles(dir)
	if err != nil {
		return install.Role{}, "", err
	}
	all, err := install.Roles(extra...)
	if err != nil {
		return install.Role{}, "", err
	}
	custom := map[string]bool{}
	for _, r := range extra {
		custom[r.Name] = true
	}
	for _, r := range all {
		if r.Name == name {
			return r, roleSource(custom, r), nil
		}
	}
	return install.Role{}, "", fmt.Errorf("no role %q; acp roles lists them", name)
}

func refuseRemoved(dir, name string) error {
	removed, err := install.RemovedRoles(dir)
	if err != nil {
		return err
	}
	if removed[name] {
		return fmt.Errorf("role %q is removed; run acp roles restore %s first", name, name)
	}
	return nil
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
