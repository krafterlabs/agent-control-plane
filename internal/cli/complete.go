package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/store"
)

func runComplete(words []string, io IO) int {
	if len(words) == 0 {
		words = []string{""}
	}
	ctx := context.Background()
	src := completeSource{
		tickets: func() []string { return completionTickets(ctx, io) },
		roles:   func() []string { return completionRoles(io) },
	}
	for _, c := range completeWords(words, src) {
		fmt.Fprintln(io.Out, c)
	}
	return ExitOK
}

func completeWords(words []string, src completeSource) []string {
	cur := words[len(words)-1]
	if len(words) == 1 {
		return withPrefix(commandNames(), cur)
	}
	cmd := words[0]
	if real, ok := constants.CLI_ALIASES[cmd]; ok {
		cmd = real
	}
	if cmd == "help" {
		if len(words) == 2 {
			return withPrefix(commandNames(), cur)
		}
		return nil
	}
	if strings.HasPrefix(cur, "-") {
		return withPrefix(commandFlags(cmd), cur)
	}
	pos, takesValue := positionals(cmd, words[1:len(words)-1])
	if takesValue {
		return nil
	}
	var cands []string
	switch {
	case constants.COMPLETION_TICKET_COMMANDS[cmd]:
		cands = src.tickets()
	case cmd == "launch" && len(pos) == 0:
		cands = src.roles()
	case cmd == "roles" && len(pos) == 1 && (pos[0] == "edit" || pos[0] == "show" || pos[0] == "remove"):
		cands = src.roles()
	case len(pos) == 0:
		cands = constants.COMPLETION_WORDS[cmd]
	}
	return withPrefix(cands, cur)
}

func commandFlags(cmd string) []string {
	var names []string
	for _, f := range commandFlagSet(cmd) {
		names = append(names, "--"+f.Name)
	}
	return names
}

func commandNames() []string {
	var names []string
	for _, e := range commandTable {
		if e.Group != "" {
			names = append(names, e.Name)
		}
	}
	return names
}

func commandFlagSet(cmd string) []*flag.Flag {
	handler, ok := commands[cmd]
	if !ok {
		return nil
	}
	var out []*flag.Flag
	probe := IO{Out: io.Discard, Err: io.Discard, Getenv: func(string) string { return "" }, probe: func(fs *flag.FlagSet) {
		fs.VisitAll(func(f *flag.Flag) { out = append(out, f) })
	}}
	_, _ = handler(context.Background(), []string{"-h"}, probe)
	return out
}

func isBoolFlag(f *flag.Flag) bool {
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return ok && b.IsBoolFlag()
}

func positionals(cmd string, done []string) ([]string, bool) {
	flags := map[string]bool{}
	for _, f := range commandFlagSet(cmd) {
		flags[f.Name] = isBoolFlag(f)
	}
	var pos []string
	for i := 0; i < len(done); i++ {
		w := done[i]
		if w == "--" {
			pos = append(pos, done[i+1:]...)
			break
		}
		if !strings.HasPrefix(w, "-") {
			pos = append(pos, w)
			continue
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(w, "-"), "=")
		if isBool, known := flags[name]; known && !isBool && !hasValue {
			if i == len(done)-1 {
				return pos, true
			}
			i++
		}
	}
	return pos, false
}

func withPrefix(cands []string, prefix string) []string {
	var out []string
	for _, c := range cands {
		if strings.HasPrefix(c, prefix) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

func completionTickets(ctx context.Context, io IO) []string {
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return nil
	}
	defer a.Close()
	if a.Store == nil {
		return nil
	}
	var names []string
	_ = a.Store.View(ctx, func(tx *store.Tx) error {
		ts, err := tx.List()
		for _, t := range ts {
			names = append(names, t.Label())
		}
		return err
	})
	return names
}

func completionRoles(io IO) []string {
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return nil
	}
	extra, _ := install.LoadRoles(paths.RolesDir())
	all, err := install.Roles(extra...)
	if err != nil {
		return nil
	}
	removed, _ := install.RemovedRoles(paths.RolesDir())
	var names []string
	for _, r := range all {
		if removed[r.Name] {
			continue
		}
		names = append(names, r.Name)
	}
	return names
}
