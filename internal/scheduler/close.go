package scheduler

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func (s *Scheduler) Close(ctx context.Context, id, byOwner string, d task.Disposition, reason string) error {
	target, err := d.Target()
	if err != nil {
		return err
	}
	if d != task.Accepted && strings.TrimSpace(reason) == "" {
		return errors.New("scheduler: a non-accepted disposition needs a reason")
	}
	return s.end(ctx, id, target, reason, func(tx *store.Tx, t task.Ticket) error {
		if t.Owner == "" || t.Owner != byOwner {
			return fmt.Errorf("%w: %q", ErrNotOwner, byOwner)
		}
		if d != task.Accepted || !slices.Contains(s.Rules.ReviewRequired, t.Brief.Role) {
			return nil
		}
		return reviewPassed(tx, t)
	}, "")
}

func (s *Scheduler) Rework(ctx context.Context, id, byOwner string) error {
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		all, err := tx.List()
		if err != nil {
			return err
		}
		var t task.Ticket
		g := task.Graph{}
		byID := map[string]task.Ticket{}
		for _, x := range all {
			byID[x.ID] = x
			if x.ID == id {
				t = x
			}
			for _, d := range x.Deps {
				g[x.ID] = append(g[x.ID], d.On)
			}
		}
		if t.ID == "" {
			return store.ErrNotFound
		}
		if t.Owner == "" || t.Owner != byOwner {
			return ErrNotOwner
		}

		switch t.State {
		case task.Closed, task.Failed, task.Stale:
		default:
			return fmt.Errorf("scheduler: %s is %s; close it as failed or dropped before reworking", id, t.State)
		}
		for _, dep := range g.Dependents(id) {
			if byID[dep].State == task.Reserved {
				return fmt.Errorf("scheduler: dependent %s is launching; retry in a moment", dep)
			}
		}
		if _, err := tx.BumpGeneration(id); err != nil {
			return err
		}
		if err := tx.RefreshDeps(id); err != nil {
			return err
		}
		from := t.State
		why := t.Reason
		if from == task.Closed {
			why = ""
		}
		if err := tx.Event(id, constants.EVENT_REWORK_NOTE, why); err != nil {
			return err
		}
		if from == task.Closed {
			if err := tx.Move(id, from, task.Stale, "rework requested"); err != nil {
				return err
			}
			from = task.Stale
		}
		if err := tx.Move(id, from, task.Queued, "rework requeued"); err != nil {
			return err
		}
		why = "upstream " + id + " reworked"
		for _, dep := range g.Dependents(id) {
			d := byID[dep]
			switch d.State {
			case task.Running, task.Uncertain, task.Reported:
				if err := tx.Move(dep, d.State, task.Blocked, why+"; the owner must close it"); err != nil {
					return err
				}
			case task.Blocked:
				if err := tx.SetReason(dep, why+"; the owner must close it"); err != nil {
					return err
				}
			case task.Queued, task.Closed:
				if err := tx.Move(dep, d.State, task.Stale, why); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *Scheduler) OperatorClose(ctx context.Context, id, attempt string, d task.Disposition, reason string) error {
	if d == task.Accepted {
		return errors.New("scheduler: acceptance is owner-only")
	}
	target, err := d.Target()
	if err != nil {
		return err
	}
	if strings.TrimSpace(reason) == "" {
		return errors.New("scheduler: a reason is required")
	}
	return s.end(ctx, id, target, reason, func(_ *store.Tx, t task.Ticket) error {
		if t.Attempt != attempt {
			return ErrChanged
		}
		return nil
	}, string(d)+": "+reason)
}

func (s *Scheduler) end(ctx context.Context, id string, target task.State, reason string, allowed func(*store.Tx, task.Ticket) error, operatorNote string) error {
	var before task.Ticket
	var sess store.Session
	read := func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil {
			return err
		}
		if err := allowed(tx, t); err != nil {
			return err
		}
		before = t
		sess, _ = tx.GetSession(task.SessionID(id))
		_, err = task.Transition(t.State, target)
		return err
	}
	if err := s.Store.View(ctx, read); err != nil {
		return err
	}
	attempt := before.Attempt
	if err := s.killAttempt(ctx, sess, attempt); err != nil {
		return err
	}
	launching := before.State == task.Reserved
	err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := read(tx); err != nil {
			return err
		}
		if before.Attempt != attempt {
			return ErrChanged
		}
		if err := tx.Move(id, before.State, target, reason); err != nil {
			return err
		}
		if operatorNote == "" {
			return nil
		}
		return tx.Event(id, "operator-close", operatorNote)
	})
	if err != nil {
		return err
	}
	s.dropBrief(id)
	if launching {
		return s.killAttempt(ctx, sess, attempt)
	}
	return nil
}

func (s *Scheduler) killAttempt(ctx context.Context, sess store.Session, attempt string) error {
	if attempt == "" {
		return nil
	}
	if sess.ID != "" && sess.Attempt == attempt {
		return s.kill(ctx, terminal.Handle{Locator: sess.Locator, Birth: sess.Birth, AttemptID: sess.Attempt})
	}
	obs, err := s.Host.Inventory(ctx)
	if err != nil {
		return err
	}
	for _, o := range obs {
		if o.Alive && o.AttemptID == attempt {
			if err := s.kill(ctx, o.Handle); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Scheduler) kill(ctx context.Context, h terminal.Handle) error {
	if err := s.Host.Kill(ctx, h); err != nil && !errors.Is(err, terminal.ErrGone) && !errors.Is(err, terminal.ErrIdentity) {
		return err
	}
	return nil
}
