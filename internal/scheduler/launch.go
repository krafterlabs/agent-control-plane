package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func (s *Scheduler) writeBrief(ctx context.Context, t task.Ticket) (string, error) {
	if s.BriefDir == "" {
		return "", nil
	}
	if err := os.MkdirAll(s.BriefDir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(s.BriefDir, 0o700); err != nil {
		return "", err
	}
	text := t.Brief.Text
	if err := s.Store.View(ctx, func(tx *store.Tx) error {
		why, err := lastEvent(tx, t.ID, constants.EVENT_REWORK_NOTE)
		if why != "" {
			text += fmt.Sprintf(constants.REWORK_BRIEF_FMT, why)
		}
		return err
	}); err != nil {
		return "", err
	}
	path := task.BriefFile(s.BriefDir, t.ID)
	return path, os.WriteFile(path, []byte(text), 0o600)
}

func (s *Scheduler) dropBrief(id string) {
	if s.BriefDir != "" {
		os.Remove(task.BriefFile(s.BriefDir, id))
	}
}

func (s *Scheduler) launch(ctx context.Context, t task.Ticket) (bool, error) {
	if ours, err := s.stillReserved(ctx, t); err != nil || !ours {
		return false, err
	}
	to := s.LaunchTimeout
	if to == 0 {
		to = 20 * time.Second
	}
	lctx, cancel := context.WithTimeout(ctx, to)
	defer cancel()
	argv := s.Argv(t)
	if len(argv) == 0 {
		reason := "no command for provider " + t.Provider
		if s.Launchable != nil {
			if why := s.Launchable(t.Profile); why != "" {
				reason = why
			}
		}
		return true, s.settle(ctx, t, task.Failed, "launch failed: "+reason)
	}
	env := []string{constants.ENV_ACP_TICKET + "=" + t.ID, constants.ENV_ACP_ATTEMPT + "=" + t.Attempt, constants.ENV_ACP_ROLE + "=" + t.Brief.Role}
	briefFile, werr := s.writeBrief(ctx, t)
	if werr != nil {
		return true, s.settle(ctx, t, task.Failed, "could not write the brief file: "+werr.Error())
	}
	if briefFile != "" {
		env = append(env, constants.ENV_ACP_BRIEF_FILE+"="+briefFile)
	}
	h, err := s.Host.Launch(lctx, terminal.LaunchSpec{AttemptID: t.Attempt, Title: t.ID + " " + t.Brief.Name, CWD: t.Brief.CWD, Argv: argv, Env: env})
	switch {
	case err == nil:
		return s.adopt(ctx, t, h)
	case errors.Is(err, terminal.ErrUncertain) || errors.Is(err, context.DeadlineExceeded):

		if serr := s.settle(ctx, t, task.Uncertain, "launch outcome unknown: "+err.Error()); serr != nil {
			return true, serr
		}
		return true, s.killSuperseded(ctx, t)
	default:
		serr := s.settle(ctx, t, task.Failed, "launch failed: "+err.Error())
		s.dropBriefIfEnded(ctx, t.ID)
		return true, serr
	}
}

func (s *Scheduler) stillReserved(ctx context.Context, t task.Ticket) (ours bool, err error) {
	err = s.Store.View(ctx, func(tx *store.Tx) error {
		cur, err := tx.Get(t.ID)
		ours = err == nil && cur.Attempt == t.Attempt && cur.State == task.Reserved
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	})
	return
}

func (s *Scheduler) settle(ctx context.Context, t task.Ticket, to task.State, reason string) error {
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		cur, err := tx.Get(t.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil || cur.Attempt != t.Attempt || cur.State != task.Reserved {
			return err
		}
		return tx.Move(t.ID, task.Reserved, to, reason)
	})
}

func (s *Scheduler) adopt(ctx context.Context, t task.Ticket, h terminal.Handle) (bool, error) {
	sess := store.Session{ID: task.SessionID(t.ID), Role: t.Brief.Role, Locator: h.Locator, Birth: h.Birth, Attempt: h.AttemptID}
	wanted := false
	err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		cur, err := tx.Get(t.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil || cur.Attempt != t.Attempt {
			return err
		}
		switch cur.State {
		case task.Running, task.Reported:
			wanted = true
		case task.Reserved:
			wanted = true
			if err := tx.PutSession(sess); err != nil {
				return err
			}
			return tx.Move(t.ID, task.Reserved, task.Running, "")
		}
		return nil
	})
	if err != nil || wanted {
		return true, err
	}
	s.dropBriefIfEnded(ctx, t.ID)
	return false, s.killAttempt(ctx, sess, t.Attempt)
}

func (s *Scheduler) killSuperseded(ctx context.Context, t task.Ticket) error {
	var cur task.Ticket
	err := s.Store.View(ctx, func(tx *store.Tx) (e error) { cur, e = tx.Get(t.ID); return })
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if err == nil && cur.Attempt == t.Attempt && !cur.State.Terminal() {
		return nil
	}
	s.dropBriefIfEnded(ctx, t.ID)
	return s.killAttempt(ctx, store.Session{}, t.Attempt)
}

func (s *Scheduler) sweepBriefs(ctx context.Context) {
	if s.BriefDir == "" {
		return
	}
	entries, err := os.ReadDir(s.BriefDir)
	if err != nil || len(entries) == 0 {
		return
	}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() {
			continue
		}
		if fi, err := e.Info(); err == nil && time.Since(fi.ModTime()) > briefSweepGrace {
			s.dropBriefIfEnded(ctx, id)
		}
	}
}

func (s *Scheduler) dropBriefIfEnded(ctx context.Context, id string) {
	ended := false
	check := func(tx *store.Tx) error {
		cur, err := tx.Get(id)
		ended = errors.Is(err, store.ErrNotFound) || err == nil && cur.State.Terminal()
		return nil
	}
	if s.Store.View(ctx, check) != nil || !ended {
		return
	}
	s.Store.Tx(ctx, func(tx *store.Tx) error {
		if check(tx); ended {
			s.dropBrief(id)
		}
		return nil
	})
}
