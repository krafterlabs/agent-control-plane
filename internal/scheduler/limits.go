package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) enforceLimits(ctx context.Context) error {
	var running []task.Ticket
	var used, sonnet map[string]int
	if err := s.Store.View(ctx, func(tx *store.Tx) (err error) {
		if running, err = tx.List(task.Running); err != nil {
			return err
		}
		in, err := s.quotaIn(tx)
		used, sonnet = in.Quota, in.Sonnet
		return err
	}); err != nil {
		return err
	}
	var errs []error
	for _, t := range running {
		pool := "quota"
		quota, known := used[t.Provider]
		if week, ok := sonnet[t.Provider]; ok && s.Rules.RunsSonnet(s.Rules.Profiles[t.Profile]) && (!known || week > quota) {
			pool, quota, known = "Sonnet week", week, true
		}
		reason := limitReason(s.now().Sub(time.UnixMilli(t.ReservedAt)), s.Rules.Profiles[t.Profile].MaxMinutes, pool, quota, known, s.Rules.Providers[t.Provider].StopCeilingPct)
		if reason == "" {
			continue
		}
		err := s.end(ctx, t.ID, task.Blocked, reason, func(_ *store.Tx, now task.Ticket) error {
			if now.State != task.Running || now.Attempt != t.Attempt {
				return ErrChanged
			}
			return nil
		}, "")
		if !errors.Is(err, ErrChanged) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func limitReason(age time.Duration, maxMinutes int, pool string, quota int, quotaKnown bool, stopPct int) string {
	switch {
	case maxMinutes > 0 && age >= time.Duration(maxMinutes)*time.Minute:
		return fmt.Sprintf("ran past the %d minute limit%s", maxMinutes, constants.LIMIT_STOPPED_HINT)
	case stopPct > 0 && quotaKnown && quota >= stopPct:
		return fmt.Sprintf("%s %d%% reached the stop ceiling %d%%%s", pool, quota, stopPct, constants.LIMIT_STOPPED_HINT)
	}
	return ""
}
