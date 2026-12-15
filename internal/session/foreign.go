package session

import (
	"context"
	"path/filepath"
	"strings"
)

func (m *Manager) Foreign(ctx context.Context, p Scanner, names map[string][]string) (map[string]int, error) {
	obs, err := m.Host.Inventory(ctx)
	if err != nil {
		return nil, err
	}
	managed := map[string]bool{}
	for _, o := range obs {
		managed[o.Birth] = true
	}
	pids, err := p.Pids()
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, pid := range pids {
		argv, err := p.Cmdline(pid)
		if err != nil {
			continue
		}
		name := providerOf(argv, names)
		if name == "" || underManaged(p, pid, managed) {
			continue
		}
		out[name]++
	}
	return out, nil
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
