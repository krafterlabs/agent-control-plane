package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"acp/internal/constants"
	"acp/internal/proc"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/utils"
)

func (ProcFS) Parent(pid int) (int, error) { return proc.Parent(pid) }

func (ProcFS) Cmdline(pid int) ([]string, error) { return proc.Cmdline(pid) }

func (ProcFS) Birth(pid int) (string, error) { return proc.Birth(pid) }

func (ProcFS) Pids() ([]int, error) { return proc.Pids() }

func (m *Manager) Caller(ctx context.Context, p Proc, pid int) (store.Session, error) {
	chain := ancestors(p, pid)
	var found store.Session
	err := m.Store.View(ctx, func(tx *store.Tx) error {
		for _, a := range chain {
			b, err := p.Birth(a)
			if err != nil {
				continue
			}
			s, err := tx.SessionByBirth(b)
			if err == nil {
				found = s
				return nil
			}
		}
		return ErrUnknownCaller
	})
	return found, err
}

func (m *Manager) EnrollCaller(ctx context.Context, p Proc, pid int, role string) (store.Session, error) {
	chain := ancestors(p, pid)
	if len(chain) == 0 {
		return store.Session{}, errors.New("session: cannot find an agent process above this command")
	}
	obs, err := m.Host.Inventory(ctx)
	if err != nil {
		return store.Session{}, err
	}

	for _, a := range chain {
		b, err := p.Birth(a)
		if err != nil {
			if role == "orchestrator" {
				return store.Session{}, fmt.Errorf("%w: cannot verify process %d is not a managed worker", ErrNotPermitted, a)
			}
			continue
		}
		for _, o := range obs {
			if o.Birth == b && role == "orchestrator" {
				return store.Session{}, fmt.Errorf("%w: managed workers cannot enroll as orchestrator", ErrNotPermitted)
			}
			if o.Alive && o.Birth == b {
				s := store.Session{ID: constants.SESSION_RUN_PREFIX + o.AttemptID, Role: role, Locator: o.Locator, Birth: o.Birth, Attempt: o.AttemptID}
				return s, m.Store.Tx(ctx, func(tx *store.Tx) error {
					if id, err := tx.TicketByAttempt(o.AttemptID); err == nil {
						s.ID = task.SessionID(id)
					} else if existing, err := tx.SessionByAttempt(o.AttemptID); err == nil {
						s.ID = existing.ID
					}
					return tx.PutSession(s)
				})
			}
		}
	}

	agent := agentAncestor(p, chain)
	b, err := p.Birth(agent)
	if err != nil {
		return store.Session{}, err
	}
	s := store.Session{ID: "ext-" + strings.ReplaceAll(b, ":", "-"), Role: role, Locator: PID_LOCATOR_PREFIX + strconv.Itoa(agent), Birth: b}
	return s, m.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := refuseDemotion(tx, b, role); err != nil {
			return err
		}
		return tx.PutSession(s)
	})
}

func refuseDemotion(tx *store.Tx, birth, role string) error {
	if utils.SessionRole(role) != constants.SESSION_ROLE_WORKER {
		return nil
	}
	old, err := tx.SessionByBirth(birth)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil
	case err != nil:
		return err
	case old.Role == constants.SESSION_ROLE_ORCHESTRATOR:
		return fmt.Errorf("%w: this agent is already enrolled as orchestrator (a native subagent shares that session and needs no enrollment; the operator can change roles in `acp tui`)", ErrNotPermitted)
	}
	return nil
}

func ancestors(p Proc, pid int) []int {
	var out []int
	for i := 0; i < 64; i++ {
		pp, err := p.Parent(pid)
		if err != nil || pp <= 1 {
			break
		}
		out = append(out, pp)
		pid = pp
	}
	return out
}

func transientShell(argv []string) bool {
	if len(argv) < 2 {
		return false
	}
	switch base := argv[0][strings.LastIndexByte(argv[0], '/')+1:]; strings.TrimPrefix(base, "-") {
	case "sh", "bash", "zsh", "dash", "fish", "ksh":
	default:
		return false
	}
	for _, a := range argv[1:] {
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "c") {
			return true
		}
		if !strings.HasPrefix(a, "-") {
			break
		}
	}
	return false
}

func agentAncestor(p Proc, chain []int) int {
	for _, a := range chain {
		if argv, err := p.Cmdline(a); err != nil || !transientShell(argv) {
			return a
		}
	}
	return chain[len(chain)-1]
}
