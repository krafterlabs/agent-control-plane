package session

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"acp/internal/terminal"
)

func (m *Manager) Agents(p Scanner, names map[string][]string, obs []terminal.Observation) ([]Running, error) {
	managed := births(obs)
	pids, err := p.Pids()
	if err != nil {
		return nil, err
	}
	found := map[int]string{}
	for _, pid := range pids {
		if argv, err := p.Cmdline(pid); err == nil {
			if app := providerOf(argv, names); app != "" && !underManaged(p, pid, managed) {
				found[pid] = app
			}
		}
	}
	var out []Running
	for pid, app := range found {
		b, err := p.Birth(pid)
		if err != nil || insideAny(p, pid, found) {
			continue
		}
		out = append(out, Running{PID: pid, Birth: b, App: app})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out, nil
}

func AgentOf(p Proc, pid int, names map[string][]string) (birth, app string, ok bool) {
	for _, a := range ancestors(p, pid) {
		argv, err := p.Cmdline(a)
		if err != nil {
			continue
		}
		name := providerOf(argv, names)
		if name == "" {
			continue
		}
		if b, err := p.Birth(a); err == nil {
			birth, app, ok = b, name, true
		}
	}
	return birth, app, ok
}

func (m *Manager) managedBirths(ctx context.Context) (map[string]bool, error) {
	obs, err := m.Host.Inventory(ctx)
	if err != nil {
		return nil, err
	}
	return births(obs), nil
}

func births(obs []terminal.Observation) map[string]bool {
	out := map[string]bool{}
	for _, o := range obs {
		out[o.Birth] = true
	}
	return out
}

func insideAny(p Proc, pid int, found map[int]string) bool {
	for _, a := range ancestors(p, pid) {
		if _, ok := found[a]; ok {
			return true
		}
	}
	return false
}

func providerOf(argv []string, names map[string][]string) string {
	if len(argv) == 0 {
		return ""
	}
	exe := filepath.Base(argv[0])
	if interpreters[exe] && len(argv) > 1 {
		exe = filepath.Base(argv[1])
	}
	for provider, list := range names {
		for _, n := range list {
			if strings.EqualFold(exe, n) {
				return provider
			}
		}
	}
	return ""
}

func underManaged(p Proc, pid int, managed map[string]bool) bool {
	for i := 0; i < 64 && pid > 1; i++ {
		if b, err := p.Birth(pid); err == nil && managed[b] {
			return true
		}
		pp, err := p.Parent(pid)
		if err != nil {
			return false
		}
		pid = pp
	}
	return false
}
