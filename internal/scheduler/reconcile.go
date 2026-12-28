package scheduler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func (s *Scheduler) Reconcile(ctx context.Context) error {
	runningBefore := map[string]string{}
	if err := s.Store.View(ctx, func(tx *store.Tx) error {
		ts, err := tx.List(task.Running)
		for _, t := range ts {
			runningBefore[t.ID] = t.Attempt
		}
		return err
	}); err != nil {
		return err
	}
	obs, err := s.Host.Inventory(ctx)
	if err != nil {
		return err
	}
	live := map[string]terminal.Observation{}
	for _, o := range obs {
		if o.Alive && o.AttemptID != "" {
			live[o.AttemptID] = o
		}
	}
	if err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		ts, err := tx.List(task.Reserved, task.Uncertain, task.Running)
		if err != nil {
			return err
		}
		for _, t := range ts {
			o, ok := live[t.Attempt]
			switch {
			case ok && t.State != task.Running:
				if err := tx.PutSession(store.Session{ID: task.SessionID(t.ID), Role: t.Brief.Role, Locator: o.Locator, Birth: o.Birth, Attempt: o.AttemptID}); err != nil {
					return err
				}
				if err := tx.Move(t.ID, t.State, task.Running, "adopted after reconcile"); err != nil {
					return err
				}
			case !ok && t.State == task.Running:
				if runningBefore[t.ID] != t.Attempt {
					continue
				}
				if err := tx.Move(t.ID, task.Running, task.Blocked, "terminal lost: not observed after launch; the owner must close it as failed or dropped, then resubmit"); err != nil {
					return err
				}
			case !ok && t.State != task.Running:
				age := s.now().Sub(time.UnixMilli(t.ReservedAt))
				if age < s.grace() {
					continue
				}
				if err := tx.Move(t.ID, t.State, task.Queued, "reservation absent after reconcile"); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return s.enforceLimits(ctx)
}

func (s *Scheduler) Report(ctx context.Context, id, bySession, evidence string, verdict ...string) error {
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil {
			return err
		}
		if bySession != task.SessionID(id) {
			return fmt.Errorf("%w: %s", ErrNotOwner, bySession)
		}
		if t.State == task.Reserved || t.State == task.Uncertain {
			if s, err := tx.SessionByAttempt(t.Attempt); err != nil || s.ID != bySession {
				return errors.Join(fmt.Errorf("%w: %s did not enroll in this attempt", ErrNotOwner, bySession), err)
			}
			if err := tx.Move(id, t.State, task.Running, "reported before the launch was recorded"); err != nil {
				return err
			}
			t.State = task.Running
		}
		if err := tx.Move(id, t.State, task.Reported, ""); err != nil {
			return err
		}
		if err := recordVerdict(tx, id, strings.Join(verdict, "")); err != nil {
			return err
		}
		return tx.Event(id, constants.EVENT_REPORT, evidence)
	})
}
