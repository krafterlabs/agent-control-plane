package session

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/terminal"
	"acp/internal/utils"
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

func (m *Manager) Assign(ctx context.Context, p Proc, self int, names map[string][]string, pid int, birth, role string) error {
	role = utils.SessionRole(role)
	if role != "" && role != constants.SESSION_ROLE_ORCHESTRATOR && role != constants.SESSION_ROLE_WORKER {
		return fmt.Errorf("%w: %q is not a session role", ErrNotPermitted, role)
	}
	managed, err := m.managedBirths(ctx)
	if err != nil {
		return err
	}
	if underManaged(p, self, managed) {
		return fmt.Errorf("%w: a managed worker cannot assign roles", ErrNotPermitted)
	}
	if b, err := p.Birth(pid); err != nil || b != birth {
		return fmt.Errorf("%w: process %d is no longer the agent that was listed", ErrNotPermitted, pid)
	}
	argv, err := p.Cmdline(pid)
	if err != nil || providerOf(argv, names) == "" {
		return fmt.Errorf("%w: process %d is not a known agent", ErrNotPermitted, pid)
	}
	if underManaged(p, pid, managed) {
		return fmt.Errorf("%w: a managed worker gets its role from its ticket", ErrNotPermitted)
	}
	return m.Store.Tx(ctx, func(tx *store.Tx) error {
		if role == "" {
			return tx.DeleteSessionsByBirth(birth)
		}
		s, err := tx.SessionByBirth(birth)
		if e := assignLookupError(err); e != nil {
			return e
		}
		if err != nil {
			s = store.Session{ID: "ext-" + strings.ReplaceAll(birth, ":", "-"), Locator: PID_LOCATOR_PREFIX + strconv.Itoa(pid), Birth: birth}
		}
		s.Role = role
		return tx.PutSession(s)
	})
}

func assignLookupError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	return err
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
