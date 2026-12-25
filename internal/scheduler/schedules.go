package scheduler

import (
	"context"
	"errors"
	"fmt"

	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) SubmitDue(ctx context.Context) ([]task.Ticket, error) {
	var due []store.Schedule
	open := map[string]bool{}
	if err := s.Store.View(ctx, func(tx *store.Tx) error {
		all, err := tx.Schedules()
		if err != nil {
			return err
		}
		for _, sc := range all {
			if s.now().Before(sc.Next) {
				continue
			}
			due = append(due, sc)
			if last, err := tx.Get(sc.Last); err == nil {
				open[sc.Name] = last.State != task.Closed && last.State != task.Failed && last.State != task.Dropped
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	var out []task.Ticket
	var errs []error
	for _, sc := range due {
		if !open[sc.Name] {
			tk, created, err := s.Submit(ctx, SubmitRequest{Brief: sc.Brief, Owner: sc.Owner, Receipt: fmt.Sprintf("sched-%s-%d", sc.Name, sc.Next.UnixMilli())})
			if err != nil {
				errs = append(errs, fmt.Errorf("schedule %s: %w", sc.Name, err))
			} else {
				sc.Last = tk.ID
				if created {
					out = append(out, tk)
				}
			}
		}
		sc.Next = s.now().Add(sc.Every)
		if err := s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.PutSchedule(sc) }); err != nil {
			errs = append(errs, err)
		}
	}
	return out, errors.Join(errs...)
}
