package provider

import (
	"context"
	"errors"
	"os/exec"
	"sort"

	"acp/internal/config"
)

func HostVersions(ctx context.Context, rules *config.Ruleset, run Runner) []CLIVersion {
	bins := map[string]string{}
	if rules == nil {
		for name := range adapters {
			bins[name] = name
		}
	} else {
		for name, p := range rules.Providers {
			if !p.IsEnabled() {
				continue
			}
			if _, ok := adapters[p.Adapter]; ok {
				bins[name] = p.Adapter
			}
		}
	}
	names := make([]string, 0, len(bins))
	for n := range bins {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]CLIVersion, 0, len(names))
	for _, n := range names {
		bin := bins[n]
		v, err := run(ctx, bin, "--version")
		if errors.Is(err, exec.ErrNotFound) {
			out = append(out, CLIVersion{Name: n, Binary: bin})
			continue
		}
		ver := ""
		if err == nil {
			ver = versionLine(v)
		}
		out = append(out, CLIVersion{Name: n, Binary: bin, Version: ver, Installed: true})
	}
	return out
}
