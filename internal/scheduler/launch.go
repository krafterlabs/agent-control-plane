package scheduler

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func (s *Scheduler) writeBrief(t task.Ticket) (string, error) {
	if s.BriefDir == "" {
		return "", nil
	}
	if err := os.MkdirAll(s.BriefDir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(s.BriefDir, 0o700); err != nil {
		return "", err
	}
	path := task.BriefFile(s.BriefDir, t.ID)
	return path, os.WriteFile(path, []byte(t.Brief.Text), 0o600)
}

func (s *Scheduler) dropBrief(id string) {
	if s.BriefDir != "" {
		os.Remove(task.BriefFile(s.BriefDir, id))
	}
}

func (s *Scheduler) launch(ctx context.Context, t task.Ticket) error {
	to := s.LaunchTimeout
	if to == 0 {
		to = 20 * time.Second
	}
	lctx, cancel := context.WithTimeout(ctx, to)
	defer cancel()
	argv := []string{"sh", "-c", "true"}
	if s.Argv != nil {
		argv = s.Argv(t)
		if len(argv) == 0 {
			reason := "no command for provider " + t.Provider
			if s.Launchable != nil {
				if why := s.Launchable(t.Profile); why != "" {
					reason = why
				}
			}
			return s.Store.Tx(ctx, func(tx *store.Tx) error {
				return tx.Move(t.ID, task.Reserved, task.Failed, "launch failed: "+reason)
			})
		}
	}
	env := []string{constants.ENV_ACP_TICKET + "=" + t.ID, constants.ENV_ACP_ATTEMPT + "=" + t.Attempt, constants.ENV_ACP_ROLE + "=" + t.Brief.Role}
	briefFile, werr := s.writeBrief(t)
	if werr != nil {
		return s.Store.Tx(ctx, func(tx *store.Tx) error {
			return tx.Move(t.ID, task.Reserved, task.Failed, "could not write the brief file: "+werr.Error())
		})
	}
	if briefFile != "" {
		env = append(env, constants.ENV_ACP_BRIEF_FILE+"="+briefFile)
	}
	h, err := s.Host.Launch(lctx, terminal.LaunchSpec{AttemptID: t.Attempt, Title: t.ID + " " + t.Brief.Name, CWD: t.Brief.CWD, Argv: argv, Env: env})
	switch {
	case err == nil:
		err := s.Store.Tx(ctx, func(tx *store.Tx) error {
			if err := tx.PutSession(store.Session{ID: task.SessionID(t.ID), Role: t.Brief.Role, Locator: h.Locator, Birth: h.Birth, Attempt: h.AttemptID}); err != nil {
				return err
			}
			return tx.Move(t.ID, task.Reserved, task.Running, "")
		})
		if errors.Is(err, store.ErrConflict) {

			var cur task.Ticket
			if verr := s.Store.View(ctx, func(tx *store.Tx) (e error) { cur, e = tx.Get(t.ID); return }); verr == nil && cur.State == task.Running {
				return nil
			}
		}
		return err
	case errors.Is(err, terminal.ErrUncertain) || errors.Is(err, context.DeadlineExceeded):

		return s.Store.Tx(ctx, func(tx *store.Tx) error {
			return tx.Move(t.ID, task.Reserved, task.Uncertain, "launch outcome unknown: "+err.Error())
		})
	default:
		s.dropBrief(t.ID)
		return s.Store.Tx(ctx, func(tx *store.Tx) error {
			return tx.Move(t.ID, task.Reserved, task.Failed, "launch failed: "+err.Error())
		})
	}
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
	s.Store.Tx(ctx, func(tx *store.Tx) error {
		if cur, err := tx.Get(id); errors.Is(err, store.ErrNotFound) || err == nil && cur.State.Terminal() {
			s.dropBrief(id)
		}
		return nil
	})
}
